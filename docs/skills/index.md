---
title: Skills
---

# Skills

## 功能

| 入口 | 能做什么 | 对 AI 说 |
| --- | --- | --- |
| `sshzyu-media` | 总入口，按需求分发到生图、视频或短剧技能 | 「用 sshzyu-media 帮我做一张图」 |
| `sshzyu-image` | 文生图、图生图、图片编辑 | 「用 sshzyu-image 生成一张雨夜城市图」 |
| `sshzyu-video` | 文生视频、图生视频 | 「用 sshzyu-video 把这张图做成 5 秒视频」 |
| `short-drama-novel-analyze` | 分析小说，提取人物与情节 | 「分析这篇小说，整理人物关系」 |
| `short-drama-breakdown` | 拆解剧情结构与集数 | 「把故事拆成 12 集大纲」 |
| `short-drama-develop` | 开发短剧设定与主线 | 「按这个题材开发一部短剧」 |
| `short-drama-write` | 写分集剧本与台词 | 「写第 1 集剧本」 |
| `short-drama-storyboard` | 把剧本拆成分镜 | 「把第 1 集拆成分镜表」 |
| `short-drama-image-prompts` | 生成分镜生图提示词 | 「给每个分镜写生图提示词」 |
| `short-drama-video-prompts` | 生成分镜视频提示词 | 「给每个分镜写视频提示词」 |
| `short-drama-assets` | 管理人物、场景等素材 | 「整理人物和场景素材清单」 |
| `short-drama-produce` | 按分镜批量生产画面与视频 | 「按分镜表开始生产」 |
| `short-drama-edit` | 剪辑拼接成片 | 「把素材剪成一集」 |
| `short-drama-review` | 审片检查画面与节奏 | 「审一遍成片，列出问题」 |

付费生成前，技能会先向你确认。

## 安装后验证

- Python 3.9+ 运行 `sshzyu-media/scripts/sshzyu_media.py doctor`，纯本地检查不联网，应报告各技能就绪。
- 对 AI 工具说「用 sshzyu-image 生成一张测试图」，确认它能识别技能并在付费前向你确认。
- 短剧剪辑另需本机安装 `ffmpeg` 和 `ffprobe`。
