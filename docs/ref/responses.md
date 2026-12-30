---
title: Responses
---

# Responses

OpenAI Responses 接口，Codex 等客户端使用。

`POST /v1/responses`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 模型 ID |
| `input` | string/array | <span class="req">必填</span> | 输入内容 |
| `stream` | boolean | 可选 | 流式返回 |
| `reasoning` | object | 可选 | 推理强度等 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/responses \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-6.3-astra","input":"你好"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/responses",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"gpt-6.3-astra","input":"你好"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/responses", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"gpt-6.3-astra","input":"你好"}),
});
console.log(await r.json());
```

:::

## 说明
