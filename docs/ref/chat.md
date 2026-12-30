---
title: Chat Completions
---

# Chat Completions

OpenAI 兼容对话接口，支持流式、工具调用与图片输入。

`POST /v1/chat/completions`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 模型 ID，如 gpt-6.3-astra |
| `messages` | array | <span class="req">必填</span> | 对话消息数组 |
| `stream` | boolean | 可选 | true 时 SSE 流式返回 |
| `temperature` | number | 可选 | 采样温度 |
| `tools` | array | 可选 | 工具定义 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/chat/completions \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-6.3-astra","messages":[{"role":"user","content":"你好"}]}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/chat/completions",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"gpt-6.3-astra","messages":[{"role":"user","content":"你好"}]})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/chat/completions", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"gpt-6.3-astra","messages":[{"role":"user","content":"你好"}]}),
});
console.log(await r.json());
```

:::

## 说明

流式响应为 SSE，`data: [DONE]` 结束。
