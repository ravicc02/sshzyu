---
title: Images
---

# Images

生图接口，支持流式。分组与价格见生图页。

`POST /v1/images/generations`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 生图模型 ID |
| `prompt` | string | <span class="req">必填</span> | 提示词 |
| `size` | string | 可选 | 尺寸，如 1024x1024 |
| `stream` | boolean | 可选 | 流式返回生成事件 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/images/generations \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-image-2","prompt":"雨夜的城市"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/images/generations",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"gpt-image-2","prompt":"雨夜的城市"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/images/generations", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"gpt-image-2","prompt":"雨夜的城市"}),
});
console.log(await r.json());
```

:::

## 说明

编辑图片用 `POST /v1/images/edits`，异步用 `/async` 后缀。
