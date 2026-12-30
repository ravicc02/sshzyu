---
title: Messages
---

# Messages

Anthropic 原生 Messages 接口，Claude Code 使用。请求头用 x-api-key 与 anthropic-version。

`POST /v1/messages`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | Claude 模型 ID |
| `max_tokens` | integer | <span class="req">必填</span> | 最大输出 Token |
| `messages` | array | <span class="req">必填</span> | 对话消息 |
| `system` | string | 可选 | 系统提示 |
| `stream` | boolean | 可选 | 流式返回 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/messages \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"claude-sonnet-4-5","max_tokens":1024,"messages":[{"role":"user","content":"你好"}]}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/messages",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"claude-sonnet-4-5","max_tokens":1024,"messages":[{"role":"user","content":"你好"}]})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/messages", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"claude-sonnet-4-5","max_tokens":1024,"messages":[{"role":"user","content":"你好"}]}),
});
console.log(await r.json());
```

:::

## 说明

Base URL 填 `https://sshzyu.com`，路径自动拼 `/v1/messages`。
