---
title: 认证
---

# 认证

所有 API 请求用控制台创建的 API 密钥认证。

| 协议 | 请求头 |
| --- | --- |
| OpenAI 兼容 | `Authorization: Bearer <密钥>` |
| Anthropic 原生 | `x-api-key: <密钥>`，并带 `anthropic-version: 2023-06-01` |
| Gemini 原生 | `x-goog-api-key: <密钥>` |

密钥不要写进前端代码或公开仓库。用环境变量注入：

```bash
export SSHZYU_API_KEY=sk-你的密钥
```

密钥可设额度、速率、IP 限制和过期时间，见[创建与管理密钥](/guide/keys)。
