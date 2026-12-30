---
title: 编程 Agent 接入
---

# 编程 Agent 接入

## Claude Code

```bash
export ANTHROPIC_BASE_URL=https://sshzyu.com
export ANTHROPIC_AUTH_TOKEN=sk-你的密钥
claude
```

选 Claude 分组（Kiro 0.7x 或 CCMAX 满血 1.68x）建的密钥。

## Codex

`~/.codex/config.toml`：

```toml
model_provider = "shiyu"
[model_providers.shiyu]
name = "时雨API"
base_url = "https://sshzyu.com/v1"
env_key = "SSHZYU_API_KEY"
wire_api = "responses"
```

选 GPT 分组建的密钥，模型填 `gpt-6.3-astra` 等分组支持的 ID。

## CC Switch

在控制台密钥列表点「导入到 CC Switch」，核对请求地址 `https://sshzyu.com/v1` 后启用。
