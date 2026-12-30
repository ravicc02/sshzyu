---
title: 分组、倍率与 Base URL
---

# 分组、倍率与 Base URL

倍率是实际扣费比例：官方价 $1 的用量，特惠组（0.12x）扣 $0.12。创建 API 密钥时先选分组，倍率越低单价越便宜，速度、稳定性和可用模型各组不同。下表为公开分组（2026-12-27）：

| 分组 | 倍率 | 适用 |
| --- | ---: | --- |
| ChatGPT \| 特惠 | 0.12x | GPT 模型，价格优先 |
| Chatgpt \| 高速 稳定 不降智 | 0.23x | GPT 模型，速度与稳定优先 |
| Kiro Claude 企业正价号 高智商 | 0.7x | Claude 模型 |
| CCMAX 20x 正价 满血 | 1.68x | Claude 模型，满血优先 |
| 国模聚合分组 | 1x | DeepSeek / GLM / Kimi，各供应商 0.4x |
| Gemini | 0.8x | Gemini 模型 |
| Web 生图 (超分) | 1x | 生图，见[生图](/image/) |
| 124K 生图组 全分辨率 | 1x | 生图，见[生图](/image/) |
| seedream | 1x | 生图 |
| nano-banana 生图组 | 1x | 生图，见[生图](/image/) |
| grok-video | 1x | 视频，见[视频](/video/) |
| Seedance | 1x | 视频，见[视频](/video/) |

代表模型：GPT 有 `gpt-6.3-astra`、`gpt-6.2-sol`、`gpt-6.1-sol`；国模聚合有 `deepseek-v4.1-flash`、`glm-5.3-flash`、`kimi-k3.1-pro`。

超分指生成后放大提升清晰度；124K 指支持 1K、2K、4K 分辨率档。

## Base URL 对照表

填错地址是最常见的 404 原因。按客户端填：

| 客户端 | 填什么 |
| --- | --- |
| OpenAI 兼容客户端 / SDK | Base URL 填 `https://sshzyu.com/v1` |
| Anthropic 原生 / Claude Code | `https://sshzyu.com`（不带 `/v1`） |
| CC Switch | API 请求地址填 `https://sshzyu.com/v1`，不要追加 `/chat/completions` |
| Codex（config.toml） | `base_url = "https://sshzyu.com/v1"` |
| NewMax 等 OpenAI 兼容提供商 | Base URL 填 `https://sshzyu.com/v1` |
