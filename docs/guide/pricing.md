---
title: 模型与价格
---

# 模型与价格

倍率是实际扣费比例：官方价 $1 的用量，0.12x 分组扣 $0.12。创建密钥时先选分组，倍率越低单价越便宜，速度与可用模型各组不同。分组与倍率以控制台创建密钥页和模型广场为准。

| 分组 | 倍率 | 适用 |
| --- | ---: | --- |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> ChatGPT \| 特惠 | 0.12x | GPT，价格优先 |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> 【限时】ChatGPT-不降智 免费Fast 超高缓存 | 0.2x | GPT 6.2/6.3-astra，免费 Fast |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Chatgpt \| 高速 稳定 不降智 | 0.23x | GPT，速度与稳定优先 |
| <img src="/brands/claude.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Kiro Claude 企业正价号 高智商 | 0.7x | Claude |
| <img src="/brands/claude.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> CCMAX 20x 正价 满血 | 1.68x | Claude 满血 |
| <img src="/brands/deepseek.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> <img src="/brands/glm.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> <img src="/brands/kimi.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> 国产模型聚合 | 0.4x | DeepSeek / GLM / Kimi |
| <img src="/brands/gemini.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Gemini | 0.8x | Gemini |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Web 生图（超分） | 0.05 元/张 | 生图 |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> 124K 生图组 全分辨率 | 0.17 元/张 | 生图 1K/2K/4K |
| <img src="/brands/seedream.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> seedream | 0.1 元/张 | 生图 |
| <img src="/brands/grok.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> grok-video / Seedance | 1x | 视频 |

## Base URL

| 客户端 | 填什么 |
| --- | --- |
| <img src="/brands/gpt.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> OpenAI 兼容 / SDK / Codex | `https://sshzyu.com/v1` |
| <img src="/brands/claude.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Anthropic 原生 / Claude Code | `https://sshzyu.com`（不带 `/v1`） |
| <img src="/brands/gemini.svg" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> Gemini 原生 | `https://sshzyu.com/v1beta` |
| <img src="/brands/cc-switch.png" width="16" height="16" style="display:inline-block;vertical-align:-3px" alt="" /> CC Switch | `https://sshzyu.com/v1`，不要追加 `/chat/completions` |
