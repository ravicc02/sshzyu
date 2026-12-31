---
title: magpie
---

# magpie

把时雨API 导入 magpie 后，桌面端各 Agent 走原生接口共用所选密钥，不必逐个填写端点和模型。[前往官网 ↗](https://magpie-ai.com)

## 一键导入到 magpie

先在 [API 密钥](https://sshzyu.com/keys) 创建一把密钥，然后点导入，浏览器询问是否打开 magpie 时选择允许，导入后填上密钥并启用时雨API。

[导入到 magpie](magpie://import?name=%E6%97%B6%E9%9B%A8API&baseUrl=https%3A%2F%2Fsshzyu.com&homepage=https%3A%2F%2Fsshzyu.com&endpoints=claude%2Ccodex%2Cgemini%2Cchat%2Cembeddings&agents=claude-code%2Cclaude-desktop%2Ccodex%2Cdeepseek-harness%2Cpi%2Cgemini-cli%2Copencode)

还没有安装 magpie：[点此下载](https://github.com/magpie-ai/magpie/releases/latest)。导入没反应时，确认 magpie 已安装并运行，换 Chrome 或 Edge 再点一次。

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
