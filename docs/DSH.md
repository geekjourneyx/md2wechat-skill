# 在 DeepSeek Harness 中用 md2wechat 排版微信公众号文章

[dsh-md2wechat](https://github.com/geekjourneyx/dsh-md2wechat) 是为 DeepSeek Harness（DSH）开发的公众号创作插件。你可以在对话中写作，在右侧文章面板润色正文、调整标题、切换主题和配图，再导出 HTML 或保存到公众号草稿箱。插件调用单独安装的 md2wechat CLI 完成排版和交付。

[查看插件界面](https://www.md2wechat.cn/dsh) · [DeepSeek Harness 官网](https://www.deepseek.com/en/harness/) · [其他 Agent 接入方式](README.md#agent-支持矩阵)

## 先确认版本

先看 DSH 版本，再选插件安装方式。以下以 `web` 配置为例，DSH 宿主和网页客户端须使用同一版本。

| DSH 版本 | 安装方式 | Node.js 要求 |
|---|---|---|
| `0.3.0-rc.3`、`0.3.0-rc.4` | [从适配源码构建](#dsh-03-从适配源码构建) | `^24.22.3` 或 `>=26.13.1` |
| `0.2.2-rc.5` | [安装发布包](#dsh-02-安装发布包) | `>=24.9.0` |
| `0.2.1-rc.2`、`0.2.1-rc.3`、`0.2.1-rc.4`、`0.2.1-rc.5`、`0.2.0-rc.2` | [安装发布包](#dsh-02-安装发布包) | `^22.19.0` 或 `>=24.0.0`，同时满足宿主要求 |

**两个安装包都标为 `2.0.0-rc.7`，但内容不同。** 发布页下载包支持表中的六个 0.2 版本。两个 0.3 版本需要使用[适配代码](https://github.com/geekjourneyx/dsh-md2wechat/tree/c904921a1a61dbcdd06d8aa20c43e76e82516994)，可查看[插件验收记录](https://github.com/geekjourneyx/dsh-md2wechat/blob/c904921a1a61dbcdd06d8aa20c43e76e82516994/docs/research/dsh03/README.md)。

按 [DSH 官方说明](https://github.com/deepseek-ai/deepseek-harness)准备宿主，确认终端能运行 `dsh`。通过 npm 启动的 DSH 还需要 pnpm。其他版本请先查阅[插件兼容表](https://github.com/geekjourneyx/dsh-md2wechat#多版本兼容范围)，不要强制跳过兼容检查。

## 安装 CLI 和插件

已有 CLI 可从版本检查开始。插件启动时会检查 CLI 的 v1 JSON 协议和必需命令。

```sh
npm install -g @geekjourneyx/md2wechat@3.10.0
md2wechat version --json
md2wechat capabilities --json
```

下面两种安装方式只选一种。

### DSH 0.3 从适配源码构建

使用 pnpm `11.7.0`，在空目录中运行以下命令。固定到已验证的提交，避免误用默认分支的代码。

```sh
git clone https://github.com/geekjourneyx/dsh-md2wechat.git
cd dsh-md2wechat
git checkout --detach c904921a1a61dbcdd06d8aa20c43e76e82516994
pnpm install --frozen-lockfile
pnpm pack --pack-destination ./dist
dsh plugin --profile web add ./dist/geekjourneyx-dsh-md2wechat-2.0.0-rc.7.tgz
```

### DSH 0.2 安装发布包

从[插件发布页](https://github.com/geekjourneyx/dsh-md2wechat/releases/tag/v2.0.0-rc.7)下载 `geekjourneyx-dsh-md2wechat-2.0.0-rc.7.tgz` 和 `SHA256SUMS`，放在同一目录。在该目录运行 `sha256sum --check SHA256SUMS`，macOS 可用 `shasum -a 256 --check SHA256SUMS`。校验通过后执行：

```sh
dsh plugin --profile web add ./geekjourneyx-dsh-md2wechat-2.0.0-rc.7.tgz
```

### 检查安装

```sh
dsh plugin --profile web why @geekjourneyx/dsh-md2wechat
```

确认插件版本为 `2.0.0-rc.7`，重启使用该配置的 DSH。

## 配置凭据

插件复用启动 DSH 的用户环境和 md2wechat 全局配置。已有配置可直接运行 `md2wechat doctor` 检查。首次使用时，运行 `md2wechat config init`，在本机 `~/.config/md2wechat/config.yaml` 填好[配置](CONFIG.md)后再检查。文章工作区里的配置文件不会生效。

从旧版升级时，把仅保存在 DSH 的密钥迁移到 md2wechat 的本机配置，移除插件自定义设置里的 `credentialRefs` 和 `layoutBaseUrl`，重新生成预览。不要将密钥贴到对话或文章中。

| 要做什么 | 需要的环境变量（也可使用对应的全局配置） |
|---|---|
| 预览和导出 HTML | `MD2WECHAT_API_KEY`，预览会把文章发送到[付费排版服务](../README.md#专业-api) |
| 上传微信素材、保存草稿 | 另配 `WECHAT_APPID` 和 `WECHAT_SECRET`，检查 [IP 白名单](WECHAT-CREDENTIALS.md)并准备封面 |
| 通过 CLI 备用生图 | 另配 `IMAGE_API_KEY` 和[图片服务参数](https://github.com/geekjourneyx/dsh-md2wechat#配图)。备用生图会上传候选图到微信素材库，需微信凭据和单独确认 |

## 从一篇 Markdown 到公众号草稿

把 `article.md` 和引用的本地图片放进当前会话工作区，保留相对路径。可以直接告诉助手：

> 请用 md2wechat 打开工作区里的 article.md，保留原文和图片，生成公众号排版预览。我先看效果，暂时不要上传素材或保存草稿。

点击「打开文章」或「预览与调整文章」，在右侧检查标题、正文和图片。需要添加卡片或分割线时，在「正文配图与文字建议」中点击「高级排版」，审阅建议后应用。每篇最多 8 个模块，已有模块也计入上限。切换主题或改稿后，重新生成预览并审阅。

- **只要 HTML**，审阅后直接导出，无需封面和微信凭据。
- **保存公众号草稿**，先核对 md2wechat 当前选中的公众号，插件会使用该账号。选好封面，点击「存为草稿」，确认上传所选素材。图片换成微信链接后，再检查最终预览，点击「确认保存到草稿箱」。到公众号后台核对未发布草稿，正式发布由你在后台完成。

## 常见问题

**终端能运行 CLI，插件却找不到？** 检查启动 DSH 的进程能否从 PATH 找到 `md2wechat`。也可以在启动前设置 `MD2WECHAT_BINARY_PATH` 为可执行文件的绝对路径，再从同一终端重启 DSH。

**升级后插件无法启用？** 先核对宿主、网页客户端和插件三个版本。如果使用表中的 DSH 0.3 版本，即使插件显示为 `2.0.0-rc.7`，也要确认安装的是适配源码构建的包。

**保存时超时了怎么办？** 先到公众号后台检查素材库和草稿箱，确认结果后再决定是否重试，避免重复上传或创建草稿。
