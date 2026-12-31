---
title: CC Switch
---

# CC Switch

把时雨API 作为供应商导入 CC Switch，Claude Code、Codex、Gemini CLI 共用同一把密钥，切换不用改配置文件。[前往官网 ↗](https://ccswitch.io)

## 一键导入到 CC Switch

把时雨API 作为一个服务商导入 CC Switch，各 Agent 共用所选密钥、走原生接口。

1. 打开控制台的 [CC Switch 接入页](https://sshzyu.com/connect/cc-switch)，选择一把已创建的密钥。没有密钥先到 [API 密钥](https://sshzyu.com/keys) 创建。
2. 点击「导入到 CC Switch」，浏览器询问是否打开 CC Switch 时选择允许。
3. 在 CC Switch 里核对供应商为时雨API、API 请求地址为 `https://sshzyu.com/v1`，确认导入并启用。

还没有安装 CC Switch：[点此下载](https://github.com/farion1231/cc-switch/releases/latest)。

一键导入没反应时，确认 CC Switch 已安装并运行，换 Chrome 或 Edge 再点一次。

![CC Switch 接入页](../../assets/connect-cc-switch.png)

## 选择要接入的 Agent

| Agent | 说明 |
| --- | --- |
| [Claude Code / Desktop](/guide/connect/claude-code) | 终端里的编程 Agent / 桌面客户端 |
| [Codex](/guide/connect/codex) | OpenAI 编程 Agent |
| [DeepSeek Harness](/guide/connect/deepseek-harness) | DeepSeek 编程外壳 |
| [pi](/guide/connect/pi) | 极简终端 Agent |
