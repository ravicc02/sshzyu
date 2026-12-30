---
title: 客户端接入
---

# 客户端接入

## CC Switch

[CC Switch](https://ccswitch.io/zh/download) 管理 Claude、Codex 等 AI 编程工具的配置。从官网或[官方 GitHub](https://github.com/farion1231/cc-switch)下载安装。

### 一键导入

1. 在 时雨API API 密钥列表点击「导入到 CC Switch」。
2. 浏览器询问是否打开 CC Switch 时选择允许。
3. 核对 API 请求地址为 `https://sshzyu.com/v1`，选择应用并确认导入。
4. 启用 时雨API 配置，确认卡片显示为使用中。

![导入到 CC Switch](../../assets/站点内一键导入css-1.png)

![确认导入](../../assets/站点内一键导入css-2.png)

一键导入没反应时，确认 CC Switch 已安装并运行，换 Chrome 或 Edge 再点一次。

### 手动添加供应商

![添加新供应商](../../assets/ccs自定义-1.png)

| 字段 | 填写内容 |
| --- | --- |
| 供应商名称 | 时雨API |
| 官网链接 | `https://sshzyu.com` |
| API 密钥 | 在 时雨API API 密钥页面创建的密钥 |
| API 请求地址 | `https://sshzyu.com/v1`，不要自行追加 `/chat/completions` |
| 默认模型 | 当前分组实际支持的完整模型 ID |

![字段填写](../../assets/ccs自定义-2.png)

## Codex

推荐在 API 密钥列表点「导入到 CC Switch」或「使用密钥」，用页面为当前分组生成的配置。手动编辑 `~/.codex/config.toml`（Windows 为 `%USERPROFILE%\.codex\config.toml`）：

```toml
model = "gpt-6.3-astra"
model_provider = "sshzyu"

[model_providers.sshzyu]
name = "时雨API"
base_url = "https://sshzyu.com/v1"
env_key = "SSHZYU_API_KEY"
wire_api = "responses"
```

```powershell
$env:SSHZYU_API_KEY = "你的 时雨API API 密钥"
```

`model` 换成你分组支持的模型 ID，复制控制台显示的完整 ID。Codex 需要分组提供 Responses 兼容入口。

Codex 仍要求登录官方账户时，完全退出 Codex，确认 CC Switch 中 时雨API 显示使用中，再重新启动。

## Claude Code / Anthropic 原生

Claude 分组（Kiro、CCMAX 等）支持 Anthropic 原生协议，Claude Code 可直连。地址**不带 `/v1`**：

```bash
export ANTHROPIC_BASE_URL="https://sshzyu.com"
export ANTHROPIC_AUTH_TOKEN="你的 时雨API API 密钥"
claude
```

```powershell
$env:ANTHROPIC_BASE_URL = "https://sshzyu.com"
$env:ANTHROPIC_AUTH_TOKEN = "你的 时雨API API 密钥"
claude
```

也可以用 CC Switch 一键导入 Claude 配置，Claude Code 地址为 `https://sshzyu.com`，不带 `/v1`。

## NewMax

[NewMax](https://newmax.cc/download) 添加自定义提供商：设置 → 模型 → 添加提供商，类型选 OpenAI（兼容）。

| 字段 | 值 |
| --- | --- |
| 供应商类型 | OpenAI（兼容） |
| Base URL | `https://sshzyu.com/v1` |
| API 密钥 | 在 时雨API API 密钥页面创建的密钥 |
| 模型 | 当前分组实际支持的模型 ID |

![NewMax 添加提供商](../../assets/newmax导入-1.png)

![NewMax 填写字段](../../assets/newmax导入-2.png)

已在 CC Switch 添加 时雨API 的，也可以在 NewMax「添加模型」里选择「从 CC Switch 导入」。
