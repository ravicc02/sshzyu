---
title: 媒体任务
---

# 媒体任务

生图和视频都有同步与异步两种方式。生成耗时长时用异步：提交后拿任务 ID 轮询状态，完成后取结果。

| 能力 | 同步 | 异步 |
| --- | --- | --- |
| 生图 | `POST /v1/images/generations` | `POST /v1/images/generations/async`，`GET /v1/images/tasks/{task_id}` |
| 图片编辑 | `POST /v1/images/edits` | `POST /v1/images/edits/async` |
| 视频 | — | `POST /v1/videos/generations`，`GET /v1/videos/generations/{request_id}`，内容 `GET .../content` |
| 批量生图 | — | `POST /v1/images/batches` |

轮询间隔 2–5 秒，状态为完成后再下载内容。细节见[生图接口](/image/)与[视频接口](/video/)。
