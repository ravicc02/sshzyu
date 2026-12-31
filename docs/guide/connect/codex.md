---
title: Codex
---

# Codex

OpenAI 终端编程智能体，走原生 Responses 协议，时雨API 已兼容，配置一次即可使用 GPT 系列模型。[前往官网 ↗](https://developers.openai.com/codex)

## 1. 安装

**macOS / Linux**

```bash
curl -fsSL https://chatgpt.com/codex/install.sh | sh
```

**Windows**

```bash
powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"
```

**npm**

```bash
npm install -g @openai/codex
```

任选一种方式安装，装完运行 `codex --version` 验证。

## 2. 接入时雨API

打开控制台的 [Codex 接入页](https://sshzyu.com/connect/codex)，选择已创建的密钥，用 CC Switch 或 magpie 一键导入。没有密钥先到 [API 密钥](https://sshzyu.com/keys) 创建。

### 或手动配置

不用导入工具时，把下面配置写入 `~/.codex/config.toml`，并把密钥写入 `~/.codex/auth.json`。

**config.toml**

```toml
model_provider = "shiyu"
model = "gpt-6.3-astra"

[model_providers.shiyu]
name = "时雨API"
base_url = "https://sshzyu.com/v1"
wire_api = "responses"
env_key = "SHIYU_API_KEY"
```

**auth.json**

```json
{
  "SHIYU_API_KEY": "sk-在这里填你的密钥"
}
```

- 也可以改用环境变量：`export SHIYU_API_KEY="你的密钥"`，与 auth.json 二选一。
- 密钥需绑定含 GPT 模型的分组，改完新开终端运行 `codex`。

## 3. 启动

新开终端，在项目目录里运行：

```bash
codex
```
