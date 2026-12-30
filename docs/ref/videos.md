---
title: Videos
---

# Videos

视频生成，异步任务：提交后轮询状态再取内容。

`POST /v1/videos/generations`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 视频模型 ID |
| `prompt` | string | <span class="req">必填</span> | 提示词 |
| `duration` | integer | 可选 | 时长秒 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/videos/generations \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"grok-video","prompt":"海浪拍岸"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/videos/generations",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"grok-video","prompt":"海浪拍岸"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/videos/generations", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"grok-video","prompt":"海浪拍岸"}),
});
console.log(await r.json());
```

:::

## 说明

状态 `GET /v1/videos/generations/{request_id}`，内容加 `/content`。
