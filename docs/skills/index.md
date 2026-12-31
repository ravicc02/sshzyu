---
title: Skills
---

# Skills

时雨API 媒体 Skill 套件让 AI 编程工具直接调用本站生图、视频和短剧生产能力。发行包：[sshzyu-media.zip](/install/sshzyu-media.zip)。

套件共 14 个入口：

- 总入口：`sshzyu-media`
- 生图：`sshzyu-image`
- 视频：`sshzyu-video`
- 短剧：11 个 `short-drama-*` 阶段技能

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

## 手动安装

1. 下载 [sshzyu-media.zip](/install/sshzyu-media.zip) 并解压。
2. 检查目标 Skill 目录是否已有同名技能；有冲突先决定保留还是替换。
3. 把 `skills/` 下每个技能目录放到同一安装根，确认 `<安装根>/<技能名>/SKILL.md` 存在。`sshzyu-media`、`sshzyu-image`、`sshzyu-video` 必须同根，缺失会导致视频技能直接退出；`short-drama-*` 可独立安装。
4. NewMax 用户用应用内正式 Skill 安装器安装该 ZIP。
5. 配置凭据：图片读 `sshzyu-image/.env` 的 `SSHZYU_API_KEY`（也支持环境变量），视频只读 `sshzyu-video/.env` 的 `SSHZYU_VIDEO_API_KEY`，两者须用不同分组的 API 密钥。

## 安装后验证

- Python 3.9+ 运行 `sshzyu-media/scripts/sshzyu_media.py doctor`，纯本地检查不联网，应报告各技能就绪。
- 对 AI 工具说「用 sshzyu-image 生成一张测试图」，确认它能识别技能并在付费前向你确认。
- 短剧剪辑另需本机安装 `ffmpeg` 和 `ffprobe`。
