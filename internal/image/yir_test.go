package image

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/geekjourneyx/md2wechat-skill/internal/config"
)

const yirTestURL = "https://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com/cup.png?sig=x%2Fy"
const yirQuote = `{"primary":{"amount":"0.005","kind":"fixed"},"supply":{"available":true,"issues":[]}}`
const yirQueued = `{"id":"job-1","status":"queued","error":null}`

func TestYirImage(t *testing.T) {
	provider, err := NewProvider(&config.Config{ImageProvider: "yir", ImageAPIKey: "test", ImageSize: "1600x900"})
	if err != nil {
		t.Fatal(err)
	}
	p := provider.(*YirProvider)
	p.pollInterval = 0
	var posts, polls int
	p.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "gateway.yir.ai" || r.Header.Get("Authorization") != "Bearer test" || !strings.HasPrefix(r.UserAgent(), "md2wechat/") {
			t.Fatal("unexpected gateway headers or host")
		}
		if r.Method == "GET" {
			polls++
			if r.URL.Path != "/v1/jobs/job-1" || r.Header.Get("Idempotency-Key") != "" {
				t.Fatal(r.URL.Path)
			}
			switch polls {
			case 1:
				return nil, errors.New("timeout")
			case 2:
				return jsonResponse(503, ""), nil
			case 3:
				return jsonResponse(200, `{"status":"delivering","error":null}`), nil
			default:
				return jsonResponse(200, `{"id":"job-1","status":"succeeded","error":null,"result":{"availability":"available","files":[{"url":"`+yirTestURL+`","media_type":"image/png"}]}}`), nil
			}
		}
		posts++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if r.Method != "POST" || body["model"] != "alibaba/z-image-turbo" || body["parameters"].(map[string]any)["aspect_ratio"] != "16:9" || body["input"].(map[string]any)["prompt"] != "cup" {
			t.Fatal(body)
		}
		if r.URL.Path == "/v1/images/quotes" && body["max_cost"] == nil {
			return jsonResponse(200, yirQuote), nil
		}
		if r.URL.Path != "/v1/images/generations" || r.Header.Get("Idempotency-Key") == "" || body["max_cost"] != "0.005" {
			t.Fatal("submission missing key or cap")
		}
		return jsonResponse(200, yirQueued), nil
	})
	got, err := p.Generate(t.Context(), "cup")
	if err != nil || posts != 2 || polls != 4 || got.URL != yirTestURL || got.Model != "alibaba/z-image-turbo" {
		t.Fatal(got, err, posts, polls)
	}
}

func TestYirStopsOnBadResponses(t *testing.T) {
	for name, replies := range map[string][]string{
		"unavailable":    {`{"supply":{"available":false}}`},
		"invalid id":     {yirQuote, `{"id":"../other"}`},
		"failure":        {yirQuote, yirQueued, `{"status":"failed","error":{"code":"policy_denied"}}`},
		"invalid result": {yirQuote, yirQueued, `{"status":"succeeded","result":{"availability":"available","files":[{"url":"https://127.0.0.1/a","media_type":"image/png"}]}}`},
		"redirect":       {yirQuote, "redirect"},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := NewYirProvider(&config.Config{ImageAPIKey: "test-secret"})
			if err != nil {
				t.Fatal(err)
			}
			p.pollInterval = 0
			p.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if len(replies) == 0 {
					t.Fatal("unexpected additional request")
				}
				reply := replies[0]
				replies = replies[1:]
				if reply == "redirect" {
					resp := jsonResponse(307, "test-secret")
					resp.Header.Set("Location", "https://other.example/")
					return resp, nil
				}
				return jsonResponse(200, reply), nil
			})
			if _, err := p.Generate(t.Context(), "cup"); err == nil || strings.Contains(err.Error(), "test-secret") || len(replies) != 0 {
				t.Fatal("expected sanitized error")
			}
		})
	}
}

func TestYirConfigAndCancellation(t *testing.T) {
	for _, cfg := range []*config.Config{{}, {ImageAPIKey: "test", ImageAPIBase: "https://other.example"}} {
		if _, err := NewYirProvider(cfg); err == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
	p, err := NewYirProvider(&config.Config{ImageAPIKey: "test"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	p.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "quotes") {
			return jsonResponse(200, yirQuote), nil
		}
		cancel()
		return jsonResponse(200, yirQueued), nil
	})
	defer cancel()
	if _, err := p.Generate(ctx, "cup"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := yirAspectRatio("0x1024"); err == nil {
		t.Fatal("zero width")
	}
}

func TestYirImageLocations(t *testing.T) {
	for _, raw := range []string{yirTestURL, "https://media.example.org/output.png"} {
		if !validYirImageURL(raw) {
			t.Fatalf("rejected %s", raw)
		}
	}
	for _, raw := range []string{"https://127.0.0.1/img", "http://example.com/img", "https://user@example.org/img", "file:///tmp/foo", "https://localhost/img"} {
		if validYirImageURL(raw) {
			t.Fatalf("accepted %s", raw)
		}
	}
}
