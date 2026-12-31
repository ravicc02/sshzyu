---
title: CC Switch
---

# CC Switch

把时雨API 作为供应商导入 CC Switch，Claude Code、Codex、Gemini CLI 共用同一把密钥，切换不用改配置文件。[前往官网 ↗](https://ccswitch.io)

## 一键导入到 CC Switch

把时雨API 作为一个服务商导入 CC Switch，各 Agent 共用所选密钥、走原生接口。先在 [API 密钥](https://sshzyu.com/keys) 创建一把密钥，然后点导入，浏览器询问是否打开 CC Switch 时选择允许，导入后填上密钥、核对供应商为时雨API 并启用。

[导入到 CC Switch](ccswitch://v1/import?resource=provider&app=claude&name=%E6%97%B6%E9%9B%A8API&homepage=https%3A%2F%2Fsshzyu.com&endpoint=https%3A%2F%2Fsshzyu.com&model=claude-sonnet-4-5&configFormat=json&usageEnabled=true&usageScript=KHsKICAgIHJlcXVlc3Q6IHsKICAgICAgdXJsOiAie3tiYXNlVXJsfX0iLnJlcGxhY2UoL1wvKyQvLCAiIikucmVwbGFjZSgvXC92MSQvLCAiIikgKyAiL3YxL3VzYWdlIiwKICAgICAgbWV0aG9kOiAiR0VUIiwKICAgICAgaGVhZGVyczogeyAiQXV0aG9yaXphdGlvbiI6ICJCZWFyZXIge3thcGlLZXl9fSIgfQogICAgfSwKICAgIGV4dHJhY3RvcjogZnVuY3Rpb24ocmVzcG9uc2UpIHsKICAgICAgY29uc3QgcmVtYWluaW5nID0gcmVzcG9uc2U%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8ucXVvdGE%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8uYmFsYW5jZTsKICAgICAgY29uc3QgdW5pdCA9IHJlc3BvbnNlPy51bml0ID8%2FIHJlc3BvbnNlPy5xdW90YT8udW5pdCA%2FPyAiVVNEIjsKICAgICAgcmV0dXJuIHsKICAgICAgICBpc1ZhbGlkOiByZXNwb25zZT8uaXNfYWN0aXZlID8%2FIHJlc3BvbnNlPy5pc1ZhbGlkID8%2FIHRydWUsCiAgICAgICAgcmVtYWluaW5nLAogICAgICAgIHVuaXQKICAgICAgfTsKICAgIH0KICB9KQ%3D%3D&usageAutoInterval=30)

还没有安装 CC Switch：[点此下载](https://github.com/farion1231/cc-switch/releases/latest)。导入没反应时，确认 CC Switch 已安装并运行，换 Chrome 或 Edge 再点一次。

## 选择要接入的 Agent

| Agent | 说明 |
| --- | --- |
| [Claude Code](/guide/connect/claude-code) | 终端里的编程 Agent |
| [Claude Desktop](/guide/connect/claude-code) | 桌面客户端 |
| [Codex](/guide/connect/codex) | OpenAI 编程 Agent |
| [DeepSeek Harness](/guide/connect/deepseek-harness) | DeepSeek 编程外壳 |
| [pi](/guide/connect/pi) | 极简终端 Agent |
| [Gemini CLI](https://sshzyu.com/connect/gemini-cli) | Google 终端 Agent |
| [OpenCode](https://sshzyu.com/connect/opencode) | 开源终端 Agent |
