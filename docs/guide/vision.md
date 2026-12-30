---
title: 视觉与长文本
---

# 视觉与长文本

## 图片输入

Chat Completions 的 `messages` 里用 `image_url` 传图片（URL 或 base64 data URI），模型需支持视觉：

```json
{"model":"gpt-6.3-astra","messages":[{"role":"user","content":[
  {"type":"text","text":"这张图里有什么？"},
  {"type":"image_url","image_url":{"url":"https://example.com/a.png"}}
]}]}
```

## 长文本与缓存

长上下文重复发送时，缓存命中的输入按缓存价计费。高缓存分组对长对话和编程 Agent 更省。上下文越长首字越慢，定期压缩历史。
