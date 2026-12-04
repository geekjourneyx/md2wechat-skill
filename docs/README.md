# md2wechat 使用指南

用 Markdown 制作微信公众号文章，先选创作工具。直接在终端操作，见 [CLI 快速开始](QUICKSTART.md)。想先看看排版效果，见 [主题样稿](../README.md#排版效果)。

## Agent 支持矩阵

| 使用环境 | 接入方式 | 从哪里开始 |
|---|---|---|
| DeepSeek Harness（DSH） | dsh-md2wechat 插件 + CLI | [核对版本并打开文章编辑器](DSH.md) |
| Claude Code、Codex、OpenCode | 通用 Skill + CLI | [查看 Skill](../skills/md2wechat/SKILL.md) · [安装 CLI](INSTALL.md) |
| WorkBuddy | SkillHub 技能 + CLI | [安装技能并生成第一份预览](WORKBUDDY.md) |
| OpenClaw | ClawHub 专用 Skill + CLI | [安装与验证](OPENCLAW.md) · [专用包](../platforms/openclaw/md2wechat/SKILL.md) |
| Obsidian 中的 Claudian | Skill + CLI | [从当前笔记开始](OBSIDIAN.md) |
| Kimi Work、Hermes Agent 等 | 通用 CLI，需能执行本地命令并读取 JSON | [检查命令能力](DISCOVERY.md) · [Agent 操作手册](AGENT-GUIDE.md) |

**如何判断接入成功？** 在 Agent 实际运行的环境中执行 `md2wechat capabilities --json`，确认能读取命令列表。Skill 提供操作指引，CLI 需要单独安装。使用 DSH 插件时，还要在会话中打开文章并生成预览。

## 入门

- [安装指南](INSTALL.md)
- [新手快速开始](QUICKSTART.md)
- [配置保姆级指南](CONFIG-WALKTHROUGH.md)
- [配置指南](CONFIG.md)
- [微信凭证与 IP 白名单指南](WECHAT-CREDENTIALS.md)：包含高级版 API 固定出口配置
- [能力发现与 Prompt Catalog](DISCOVERY.md)
- [Agent 使用指南](AGENT-GUIDE.md)
- [公众号标题建议](TITLE_SUGGEST.md)
- [Agent 图片计划模式](AGENT_IMAGE_GEN.md)：当前 Agent 运行时暴露 Image Gen 时的 `--plan --json` 工作流
- [示例配置](examples/config.yaml.example)
- [完整使用说明](USAGE.md)
- [真实烟雾测试记录](SMOKE.md)
- [常见问题](FAQ.md)
- [故障排查](TROUBLESHOOTING.md)

## 架构与规范

- [架构说明](ARCHITECTURE.md)
- [设计原则](DESIGN.md)
- [Agent 协作规范](../AGENTS.md)
- [Claude Skill 规则](SKILL-RULE.md)

## 能力专题

- [**高级排版模块教程（保姆级）**](LAYOUT.md) ← API 模式专属，59 个推荐语法名（83 个场景条目；2 个兼容模块、4 个基础增强能力，共 65 项渲染层语法能力）
- [配置保姆级指南](CONFIG-WALKTHROUGH.md)
- [配置说明](CONFIG.md)
- [微信凭证与 IP 白名单指南](WECHAT-CREDENTIALS.md)：包含高级版 API 固定出口配置
- [能力发现与 Prompt Catalog](DISCOVERY.md)
- [公众号标题建议](TITLE_SUGGEST.md)
- [内置资产](CONFIG.md#内置资产)
- [真实烟雾测试记录](SMOKE.md)
- [图片服务配置](IMAGE_PROVISIONERS.md)
- [Agent 图片计划模式](AGENT_IMAGE_GEN.md)
- [OpenClaw 指南](OPENCLAW.md)
- [Obsidian / Claudian 指南](OBSIDIAN.md)
- [写作功能问答](WRITING_FAQ.md)
