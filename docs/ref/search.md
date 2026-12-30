---
title: Web Search
---

# Web Search

联网搜索接口，可用性取决于分组与模型。

`POST /v1/web_search`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `query` | string | <span class="req">必填</span> | 搜索词 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/web_search \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"query":"时雨API"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/web_search",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"query":"时雨API"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/web_search", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"query":"时雨API"}),
});
console.log(await r.json());
```

:::

## 说明
