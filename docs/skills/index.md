---
title: Skills
---

# Skills

时雨API 媒体 Skill 套件让 AI 编程工具直接调用本站生图、视频和短剧生产能力。发行包：[sshzyu-media.zip](/docs/install/sshzyu-media.zip)。

套件共 14 个入口：

- 总入口：`sshzyu-media`
- 生图：`sshzyu-image`
- 视频：`sshzyu-video`
- 短剧：11 个 `short-drama-*` 阶段技能

## 一键安装提示词（复制发给你的 AI 工具）

把下面整段复制，发送给 Claude Code、Codex、NewMax 等支持 Skill 的 AI 工具，它会替你完成下载、校验和安装：

```text
请帮我安装 时雨API 媒体 Skill 套件，严格按以下步骤执行，不要跳步：

1. 下载发行包 https://sshzyu.com/docs/install/sshzyu-media.zip 到临时目录，解压后确认顶层包含 skills/ 目录和 README.md、VERSION 文件；校验失败就停止并告诉我，不要继续。
2. 确认我的 Skill 安装根目录（例如 ~/.claude/skills、~/.codex/skills，或当前工具的 skills 目录），先问我用哪个，不要自己猜。
3. 检查安装根下是否已有同名目录（sshzyu-media、sshzyu-image、sshzyu-video、short-drama-*）。如有冲突，停止并让我选择保留原版还是替换，不得静默覆盖。
4. 无冲突后，把 ZIP 中 skills/ 下的每个技能目录整体复制到同一安装根。sshzyu-media、sshzyu-image、sshzyu-video 三个必须同根安装，缺一不可；short-drama-* 可一并安装。
5. 验收：逐个确认 <安装根>/<技能名>/SKILL.md 存在，并列出全部 14 个入口。可用 Python 3.9+ 运行 sshzyu-media/scripts/sshzyu_media.py doctor 做本地检查（不联网）。
6. 凭据配置：图片 Key 写入 sshzyu-image/.env 的 SSHZYU_API_KEY，视频 Key 写入 sshzyu-video/.env 的 SSHZYU_VIDEO_API_KEY，两者必须使用不同分组的 Key。向我索要 Key 前先说明用途；不要把 Key 输出到对话、日志或截图里。sshzyu-media 目录下的 .env 不会被使用，不要往那里写。
7. 完成后告诉我：装了哪些技能、装在哪个目录、doctor 检查结果，以及如何调用（例如对 AI 说“用 sshzyu-image 生成一张图”）。任何付费生成请求都必须先经我明确同意。
```

## 手动安装

1. 下载 [sshzyu-media.zip](/docs/install/sshzyu-media.zip) 并解压。
2. 检查目标 Skill 目录是否已有同名技能；有冲突先决定保留还是替换。
3. 把 `skills/` 下每个技能目录放到同一安装根，确认 `<安装根>/<技能名>/SKILL.md` 存在。`sshzyu-media`、`sshzyu-image`、`sshzyu-video` 必须同根，缺失会导致视频技能直接退出；`short-drama-*` 可独立安装。
4. NewMax 用户用应用内正式 Skill 安装器安装该 ZIP。
5. 配置凭据：图片读 `sshzyu-image/.env` 的 `SSHZYU_API_KEY`（也支持环境变量），视频只读 `sshzyu-video/.env` 的 `SSHZYU_VIDEO_API_KEY`，两者须用不同分组的 API 密钥。

## 安装后验证

- Python 3.9+ 运行 `sshzyu-media/scripts/sshzyu_media.py doctor`，纯本地检查不联网，应报告各技能就绪。
- 对 AI 工具说「用 sshzyu-image 生成一张测试图」，确认它能识别技能并在付费前向你确认。
- 短剧剪辑另需本机安装 `ffmpeg` 和 `ffprobe`。
