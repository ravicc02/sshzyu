---
title: 调用示例
---

# 调用示例

复制下面的 curl，改 API 密钥和模型名，就能跑通第一条请求。

## curl

先把 API 密钥设为环境变量（只在当前终端生效）：

```bash
export SSHZYU_API_KEY="你的 API 密钥"
```

```bash
curl https://sshzyu.com/v1/chat/completions \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-6.3-astra",
    "messages": [{"role": "user", "content": "你好，请只回复：调用成功"}]
  }'
```

`gpt-6.3-astra` 换成你分组支持的模型。成功响应：

```json
{
  "choices": [
    {
      "message": { "role": "assistant", "content": "调用成功" },
      "finish_reason": "stop"
    }
  ],
  "usage": { "prompt_tokens": 12, "completion_tokens": 4, "total_tokens": 16 }
}
```

## 接入参数

| 参数 | 值 |
| --- | --- |
| Base URL | `https://sshzyu.com/v1` |
| Chat Completions | `https://sshzyu.com/v1/chat/completions` |
| API 密钥 | 在 时雨API API 密钥页面创建的密钥 |
| Model | 当前分组支持的完整模型 ID |

Base URL 填 `https://sshzyu.com/v1`，填成带 `/chat/completions` 的完整地址会 404。

## PowerShell

```powershell
$env:SSHZYU_API_KEY = "你的 API 密钥"
$body = @{
    model = "gpt-6.3-astra"
    messages = @(@{ role = "user"; content = "你好，请只回复：调用成功" })
} | ConvertTo-Json -Depth 10
Invoke-RestMethod -Method Post -Uri "https://sshzyu.com/v1/chat/completions" `
    -Headers @{ Authorization = "Bearer $env:SSHZYU_API_KEY" } `
    -ContentType "application/json; charset=utf-8" `
    -Body ([Text.Encoding]::UTF8.GetBytes($body))
```

## Python

```bash
pip install openai
export SSHZYU_API_KEY="你的 API 密钥"
```

```python
import os
from openai import OpenAI

client = OpenAI(
    base_url="https://sshzyu.com/v1",
    api_key=os.environ["SSHZYU_API_KEY"],
)
resp = client.chat.completions.create(
    model="gpt-6.3-astra",
    messages=[{"role": "user", "content": "你好，请只回复：调用成功"}],
)
print(resp.choices[0].message.content)  # 调用成功
```

流式输出：

```python
stream = client.chat.completions.create(
    model="gpt-6.3-astra",
    messages=[{"role": "user", "content": "写一首短诗"}],
    stream=True,
)
for chunk in stream:
    print(chunk.choices[0].delta.content or "", end="")
```

## Anthropic Messages

Claude 分组可用 Anthropic 原生格式，模型名换成你分组支持的 Claude 模型 ID：

```bash
curl https://sshzyu.com/v1/messages \
  -H "x-api-key: $SSHZYU_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "填写分组支持的 Claude 模型 ID",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "你好，请只回复：调用成功"}]
  }'
```

## 查询可用模型

查当前 API 密钥可见的模型，不计费：

```bash
curl https://sshzyu.com/v1/models \
  -H "Authorization: Bearer $SSHZYU_API_KEY"
```
