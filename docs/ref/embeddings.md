---
title: Embeddings
---

# Embeddings

文本向量接口，分组需支持 embedding 模型。

`POST /v1/embeddings`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 向量模型 ID |
| `input` | string/array | <span class="req">必填</span> | 待向量化文本 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/embeddings \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"text-embedding-3-small","input":"你好"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/embeddings",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"text-embedding-3-small","input":"你好"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/embeddings", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"text-embedding-3-small","input":"你好"}),
});
console.log(await r.json());
```

:::

## 说明
