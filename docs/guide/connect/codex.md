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

先在 [API 密钥](https://sshzyu.com/keys) 创建一把密钥，然后点下面任意一个导入，浏览器询问是否打开时选择允许，导入后在工具里把密钥填上并启用时雨API。

- [导入到 CC Switch](ccswitch://v1/import?resource=provider&app=codex&name=%E6%97%B6%E9%9B%A8API&homepage=https%3A%2F%2Fsshzyu.com&endpoint=https%3A%2F%2Fsshzyu.com&model=gpt-6.3-astra&configFormat=json&usageEnabled=true&usageScript=KHsKICAgIHJlcXVlc3Q6IHsKICAgICAgdXJsOiAie3tiYXNlVXJsfX0iLnJlcGxhY2UoL1wvKyQvLCAiIikucmVwbGFjZSgvXC92MSQvLCAiIikgKyAiL3YxL3VzYWdlIiwKICAgICAgbWV0aG9kOiAiR0VUIiwKICAgICAgaGVhZGVyczogeyAiQXV0aG9yaXphdGlvbiI6ICJCZWFyZXIge3thcGlLZXl9fSIgfQogICAgfSwKICAgIGV4dHJhY3RvcjogZnVuY3Rpb24ocmVzcG9uc2UpIHsKICAgICAgY29uc3QgcmVtYWluaW5nID0gcmVzcG9uc2U%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8ucXVvdGE%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8uYmFsYW5jZTsKICAgICAgY29uc3QgdW5pdCA9IHJlc3BvbnNlPy51bml0ID8%2FIHJlc3BvbnNlPy5xdW90YT8udW5pdCA%2FPyAiVVNEIjsKICAgICAgcmV0dXJuIHsKICAgICAgICBpc1ZhbGlkOiByZXNwb25zZT8uaXNfYWN0aXZlID8%2FIHJlc3BvbnNlPy5pc1ZhbGlkID8%2FIHRydWUsCiAgICAgICAgcmVtYWluaW5nLAogICAgICAgIHVuaXQKICAgICAgfTsKICAgIH0KICB9KQ%3D%3D&usageAutoInterval=30)
- [导入到 magpie](magpie://import?name=%E6%97%B6%E9%9B%A8API&baseUrl=https%3A%2F%2Fsshzyu.com&homepage=https%3A%2F%2Fsshzyu.com&endpoints=claude%2Ccodex%2Cgemini%2Cchat%2Cembeddings&agents=codex)

还没有工具：[下载 CC Switch](https://github.com/farion1231/cc-switch/releases/latest) · [下载 magpie](https://github.com/magpie-ai/magpie/releases/latest)。导入没反应时，确认工具已安装并运行，换 Chrome 或 Edge 再点一次。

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
