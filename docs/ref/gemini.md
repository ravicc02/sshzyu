---
title: Gemini
---

# Gemini

Gemini 原生接口。请求头 x-goog-api-key。

`POST /v1beta/models/{model}:generateContent`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `contents` | array | <span class="req">必填</span> | 对话内容 parts 数组 |
| `generationConfig` | object | 可选 | 温度、最大输出等 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1beta/models/{model}:generateContent \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"contents":[{"parts":[{"text":"你好"}]}]}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1beta/models/{model}:generateContent",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"contents":[{"parts":[{"text":"你好"}]}]})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1beta/models/{model}:generateContent", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"contents":[{"parts":[{"text":"你好"}]}]}),
});
console.log(await r.json());
```

:::

## 说明

流式用 `:streamGenerateContent`。
