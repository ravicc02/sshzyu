---
title: 语音 TTS / STT
---

# 语音 TTS / STT

文本转语音 `POST /v1/tts`；语音转文本 `POST /v1/stt`。可用性取决于分组。

`POST /v1/tts`

## 请求参数

| 参数 | 类型 | | 说明 |
| --- | --- | --- | --- |
| `model` | string | <span class="req">必填</span> | 语音模型 ID |
| `input` | string | <span class="req">必填</span> | 待合成文本（TTS） |
| `voice` | string | 可选 | 音色 |

## 示例

::: code-group

```bash [cURL]
curl https://sshzyu.com/v1/tts \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"tts-1","input":"你好","voice":"alloy"}'
```

```python [Python]
import os, requests
r = requests.post("https://sshzyu.com/v1/tts",
    headers={"Authorization": f"Bearer {os.environ['SSHZYU_API_KEY']}"},
    json={"model":"tts-1","input":"你好","voice":"alloy"})
print(r.json())
```

```js [Node]
const r = await fetch("https://sshzyu.com/v1/tts", {
  method: "POST",
  headers: { Authorization: `Bearer ${process.env.SSHZYU_API_KEY}`, "Content-Type": "application/json" },
  body: JSON.stringify({"model":"tts-1","input":"你好","voice":"alloy"}),
});
console.log(await r.json());
```

:::

## 说明
