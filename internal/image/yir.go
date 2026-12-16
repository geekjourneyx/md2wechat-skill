package image

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/geekjourneyx/md2wechat-skill/internal/config"
	"github.com/geekjourneyx/md2wechat-skill/internal/remotefile"
)

type YirProvider struct {
	key, model, size string
	client           *http.Client
	pollInterval     time.Duration
}

func NewYirProvider(cfg *config.Config) (*YirProvider, error) {
	key := strings.TrimSpace(cfg.ImageAPIKey)
	if key == "" {
		return nil, &config.ConfigError{Field: "ImageAPIKey", Message: "请设置 Yir 网关 API Key", Hint: "使用 IMAGE_API_KEY 或 api.image_key"}
	}
	if base := strings.TrimRight(strings.TrimSpace(cfg.ImageAPIBase), "/"); base != "" && base != DefaultProviderBaseURL("yir") {
		return nil, &config.ConfigError{Field: "ImageAPIBase", Message: "Yir 仅使用官方 HTTPS 网关，请移除自定义 IMAGE_API_BASE"}
	}
	model := strings.TrimSpace(cfg.ImageModel)
	if model == "" {
		model = DefaultProviderModel("yir")
	}
	size := strings.TrimSpace(cfg.ImageSize)
	if size == "" {
		size = "1024x1024"
	}
	return &YirProvider{key: key, model: model, size: size, pollInterval: 2 * time.Second, client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (*YirProvider) Name() string { return "Yir" }

type yirResponse struct {
	Primary struct {
		Amount string `json:"amount"`
	} `json:"primary"`
	Supply struct {
		Available bool `json:"available"`
	} `json:"supply"`
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  *struct {
		Code string `json:"code"`
	} `json:"error"`
	Result struct {
		Availability string `json:"availability"`
		Files        []struct {
			URL       string `json:"url"`
			MediaType string `json:"media_type"`
		} `json:"files"`
	} `json:"result"`
}

var (
	yirAmount = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	yirJobID  = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

	errYirPoll = errors.New("[Yir] 暂时无法读取任务状态")
)

func (p *YirProvider) request(ctx context.Context, path string, payload map[string]any, idempotency string) (yirResponse, error) {
	var reply yirResponse
	method := http.MethodGet
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return reply, err
		}
		body = bytes.NewReader(data)
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, DefaultProviderBaseURL("yir")+path, body)
	if err != nil {
		return reply, err
	}
	req.Header.Set("Authorization", "Bearer "+p.key)
	req.Header.Set("User-Agent", "md2wechat/3.9.0")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotency != "" {
		req.Header.Set("Idempotency-Key", idempotency)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return reply, ctx.Err()
		}
		if method == http.MethodGet {
			return reply, errYirPoll
		}
		return reply, errors.New("[Yir] 请求未确认，请在重试前核对任务记录")
	}
	defer func() { _ = resp.Body.Close() }()
	if method == http.MethodGet && (resp.StatusCode == 429 || resp.StatusCode >= 500) {
		return reply, errYirPoll
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return reply, fmt.Errorf("[Yir] 请求失败（HTTP %d）", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&reply); err != nil {
		if method == http.MethodGet {
			return reply, errYirPoll
		}
		return reply, errors.New("[Yir] 响应无效，请在重试前核对任务记录")
	}
	return reply, nil
}

// 仅按输入尺寸确定比例，实际像素由模型决定。
func yirAspectRatio(size string) (string, error) {
	if size == "auto" {
		return "", nil
	}
	w, h, err := parseSize(strings.ReplaceAll(size, ":", "x"))
	if err != nil || w <= 0 || h <= 0 {
		return "", errors.New("[Yir] 尺寸应为宽x高或宽:高")
	}
	a, b := w, h
	for b != 0 {
		a, b = b, a%b
	}
	return fmt.Sprintf("%d:%d", w/a, h/a), nil
}

func (p *YirProvider) Generate(ctx context.Context, prompt string) (*GenerateResult, error) {
	ratio, err := yirAspectRatio(p.size)
	if err != nil {
		return nil, err
	}
	params := map[string]string{}
	if ratio != "" {
		params["aspect_ratio"] = ratio
	}
	payload := map[string]any{"model": p.model, "input": map[string]string{"type": "text", "prompt": prompt}, "parameters": params}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	quote, err := p.request(ctx, "/images/quotes", payload, "")
	if err != nil {
		return nil, err
	}
	if !quote.Supply.Available || !yirAmount.MatchString(quote.Primary.Amount) {
		return nil, errors.New("[Yir] 暂无可用报价，请检查模型和比例")
	}
	payload["max_cost"] = quote.Primary.Amount
	job, err := p.request(ctx, "/images/generations", payload, rand.Text())
	if err != nil {
		return nil, err
	}
	if !yirJobID.MatchString(job.ID) {
		return nil, errors.New("[Yir] 任务 ID 无效，请先核对任务记录")
	}
	path := "/jobs/" + job.ID
	for job.Status == "queued" || job.Status == "running" || job.Status == "delivering" {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(p.pollInterval):
		}
		next, err := p.request(ctx, path, nil, "")
		if errors.Is(err, errYirPoll) {
			continue
		}
		if err != nil {
			return nil, err
		}
		job = next
	}
	if job.Status != "succeeded" || job.Result.Availability != "available" || len(job.Result.Files) == 0 {
		code := "no_image"
		if job.Error != nil && yirJobID.MatchString(job.Error.Code) {
			code = job.Error.Code
		}
		return nil, &GenerateError{Provider: p.Name(), Code: code, Message: "Yir 未返回可用图片", Hint: "请先在 Yir 核对任务状态"}
	}
	file := job.Result.Files[0]
	if !validYirImageURL(file.URL) || !strings.HasPrefix(file.MediaType, "image/") {
		return nil, errors.New("[Yir] 图片地址或类型无效")
	}
	return &GenerateResult{URL: file.URL, Model: p.model, Size: p.size}, nil
}

// 结果可来自签名 R2 链接或自定义域名。实际下载时由 remotefile 校验并绑定公网地址，逐跳检查重定向。
func validYirImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".localhost") && net.ParseIP(host) == nil
}

func downloadYirImage(ctx context.Context, rawURL string) (string, error) {
	result, err := remotefile.Download(ctx, rawURL, remotefile.Options{MaxBytes: 32 << 20, Timeout: 60 * time.Second})
	if err != nil {
		return "", errors.New("[Yir] 图片下载失败，请检查链接有效期及 32 MiB 大小限制")
	}
	return result.Path, nil
}
