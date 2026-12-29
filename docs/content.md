SSHZYU 提供统一的 AI API 接入入口。本教程按第一次使用的顺序，说明注册、充值、创建密钥、配置客户端、首次调用和用量核对。

> 本页是 API 主文档。生图和视频接口作为附加目录：[生图模型](/docs/image/)、[视频模型](/docs/video/)；媒体 Skills 安装见 [Skills](/docs/#skills) 章节。
>
> 文档更新：2026-12-27。分组、倍率与价格可能调整，以控制台创建密钥页面和模型广场为准。

> **先保护好密钥：** API 密钥相当于账户密码。请只在可信设备中使用，不要发送给陌生人，也不要放进截图、聊天记录或公开代码仓库。首次使用建议先小额充值，再用一条短消息完成测试。

## 开始前先了解

- **API 密钥相当于账户密码。** 请妥善保管，并在怀疑泄露时立即禁用旧密钥。
- **分组决定可用模型和计费规则。** 倍率、模型、速度和线路以创建密钥时的页面说明为准。
- **先小额测试。** 确认请求成功、用量记录和扣费都正常后，再进行正式调用。
- 本文的 API 地址统一使用 `https://sshzyu.com`，不要把其他网站的地址和密钥照抄过来。

![SSHZYU 首页，显示立即开始、支持的 AI 模型和 API 调用入口](assets/sshzy-home.png)

*图 1：打开 SSHZYU 后，点击“立即开始”进入注册或登录流程。*


## 分组、倍率与代表模型

创建密钥时先选分组。倍率越低单价越便宜，但速度、稳定性和可用模型不同，建议先小额测试。下表为公开分组（2026-12-27），最终以控制台创建密钥页面为准：

| 分组 | 倍率 | 适用 |
| --- | ---: | --- |
| ChatGPT \| 特惠 | 0.12x | GPT 模型，价格优先 |
| Chatgpt \| 高速 稳定 不降智 | 0.23x | GPT 模型，速度与稳定优先 |
| Kiro Claude 企业正价号 高智商 | 0.7x | Claude 模型 |
| CCMAX 20x 正价 满血 | 1.68x | Claude 模型，满血优先 |
| 国模聚合分组 | 1x | DeepSeek / GLM / Kimi，各供应商 0.4x |
| Gemini | 0.8x | Gemini 模型 |
| Web 生图 (超分) | 1x | 生图，见[生图模型](/docs/image/) |
| 124K 生图组 全分辨率 | 1x | 生图，见[生图模型](/docs/image/) |
| seedream | 1x | 生图 |
| nano-banana 生图组 | 1x | 生图，见[生图模型](/docs/image/) |
| grok-video | 1x | 视频，见[视频模型](/docs/video/) |
| Seedance | 1x | 视频，见[视频模型](/docs/video/) |

代表模型（以 `GET /v1/models` 和模型广场为准）：GPT 有 `gpt-6.3-astra`、`gpt-6.2-sol`、`gpt-6.1-sol`；国模聚合有 `deepseek-v4.1-flash`、`glm-5.3-flash`、`kimi-k3.1-pro`。不要照抄其他网站的模型名。

### Base URL 对照表

填错地址是最常见的 404 原因。按客户端填，不要混用：

| 客户端 | 填什么 |
| --- | --- |
| OpenAI 兼容客户端 / SDK | Base URL 填 `https://sshzyu.com/v1` |
| Anthropic 原生 / Claude Code | `https://sshzyu.com`（不带 `/v1`） |
| CC Switch | API 请求地址填 `https://sshzyu.com/v1`，不要追加 `/chat/completions` |
| Codex（config.toml） | `base_url = "https://sshzyu.com/v1"` |
| NewMax 等 OpenAI 兼容提供商 | Base URL 填 `https://sshzyu.com/v1` |

## Skills
SSHZYU 媒体 Skill 套件让 AI 编程工具直接调用本站生图、视频和短剧生产能力。发行包：[sshzyu-media.zip](/docs/install/sshzyu-media.zip)。套件共 14 个入口：总入口 `sshzyu-media`、生图 `sshzyu-image`、视频 `sshzyu-video`，以及 11 个 `short-drama-*` 短剧阶段技能。

### 一键安装提示词（复制发给你的 AI 工具）

把下面整段复制，发送给 Claude Code、Codex、NewMax 等支持 Skill 的 AI 工具，它会替你完成下载、校验和安装：

```text
请帮我安装 SSHZYU 媒体 Skill 套件，严格按以下步骤执行，不要跳步：

1. 下载发行包 https://sshzyu.com/docs/install/sshzyu-media.zip 到临时目录，解压后确认顶层包含 skills/ 目录和 README.md、VERSION 文件；校验失败就停止并告诉我，不要继续。
2. 确认我的 Skill 安装根目录（例如 ~/.claude/skills、~/.codex/skills，或当前工具的 skills 目录），先问我用哪个，不要自己猜。
3. 检查安装根下是否已有同名目录（sshzyu-media、sshzyu-image、sshzyu-video、short-drama-*）。如有冲突，停止并让我选择保留原版还是替换，不得静默覆盖。
4. 无冲突后，把 ZIP 中 skills/ 下的每个技能目录整体复制到同一安装根。sshzyu-media、sshzyu-image、sshzyu-video 三个必须同根安装，缺一不可；short-drama-* 可一并安装。
5. 验收：逐个确认 <安装根>/<技能名>/SKILL.md 存在，并列出全部 14 个入口。可用 Python 3.9+ 运行 sshzyu-media/scripts/sshzyu_media.py doctor 做本地检查（不联网）。
6. 凭据配置：图片 Key 写入 sshzyu-image/.env 的 SSHZYU_API_KEY，视频 Key 写入 sshzyu-video/.env 的 SSHZYU_VIDEO_API_KEY，两者必须使用不同分组的 Key。向我索要 Key 前先说明用途；不要把 Key 输出到对话、日志或截图里。sshzyu-media 目录下的 .env 不会被使用，不要往那里写。
7. 完成后告诉我：装了哪些技能、装在哪个目录、doctor 检查结果，以及如何调用（例如对 AI 说“用 sshzyu-image 生成一张图”）。任何付费生成请求都必须先经我明确同意。
```

### 手动安装

1. 下载 [sshzyu-media.zip](/docs/install/sshzyu-media.zip) 并解压。
2. 检查目标 Skill 目录是否已有同名技能；有冲突先自行决定保留还是替换，不要静默覆盖。
3. 把 `skills/` 下每个技能目录放到同一安装根，确认 `<安装根>/<技能名>/SKILL.md` 存在。`sshzyu-media`、`sshzyu-image`、`sshzyu-video` 必须同根，缺失会导致视频技能直接退出；`short-drama-*` 可独立安装。
4. NewMax 用户请用应用内正式 Skill 安装器安装该 ZIP，以安装器报告的入口为准，不要手动复制到兼容目录。
5. 配置凭据：图片读 `sshzyu-image/.env` 的 `SSHZYU_API_KEY`（也支持环境变量），视频只读 `sshzyu-video/.env` 的 `SSHZYU_VIDEO_API_KEY`，两者须用不同分组的 Key，缺失时直接失败、不互相回退。

### 安装后验证

- Python 3.9+ 运行 `sshzyu-media/scripts/sshzyu_media.py doctor`，纯本地检查不联网，应报告各技能就绪。
- 对 AI 工具说「用 sshzyu-image 生成一张测试图」，确认它能识别技能并在付费前向你确认。
- 短剧剪辑另需本机安装 `ffmpeg` 和 `ffprobe`。

## 一、注册并登录 SSHZYU

打开 [SSHZYU 注册页](https://sshzyu.com/register)，按页面提示完成注册和邮箱验证。

1. 填写可以正常接收邮件的邮箱。
2. 设置一个没有在其他网站重复使用的密码。
3. 按页面提示完成验证码或邮箱验证。
4. 注册完成后打开 [登录页](https://sshzyu.com/login)。

> 如果注册页面提示暂未开放注册，以站点首页公告为准，不要反复提交注册请求。

## 二、充值并确认余额

登录后，从侧边栏进入充值或购买入口，按页面提示完成充值。首次使用建议只充值够测试的金额。

![SSHZYU 充值中心入口和余额商品页面](assets/recharge-center.png)

*图 2：点击侧边栏底部的“充值中心”，选择需要购买的余额商品。*

1. 充值完成后刷新页面，确认账户余额已经更新。
2. 先发送一条简短测试消息，确认模型和扣费正常。
3. 如果支付成功但余额没有更新，请保留订单号和支付截图，到 QQ 群 `565037127` 联系管理员。

> 倍率、模型价格、赠送额度和退款规则可能调整，最终以 SSHZYU 当前页面和使用记录为准。

## 三、创建 API 密钥

打开 [API 密钥页面](https://sshzyu.com/keys)，点击右上角“创建密钥”。

![SSHZYU API 密钥页面，右上角显示创建密钥按钮](assets/create-key-entry.png)

*图 3：进入左侧“API 密钥”页面，点击右上角“创建密钥”。*

![SSHZYU 创建密钥弹窗，显示名称、厂商和分组选项](assets/create-key-dialog.png)

*图 4：填写密钥名称，选择厂商和分组；未显示的额度与限制项按页面实际选项设置。*

创建密钥时，建议按以下方式设置：

1. **名称：**填写容易识别的名称，例如 `我的 Codex` 或 `测试密钥`。
2. **分组：**根据页面显示的稳定性、速度、适用模型和倍率选择。
3. **自定义密钥：**新手建议关闭，让系统自动生成。
4. **IP 限制：**第一次使用建议关闭，确认固定出口 IP 后再设置。
5. **额度限制：**测试时建议设置小额度；页面中的 `0` 通常表示不限制，具体以页面提示为准。
6. **速率限制和有效期：**不熟悉时保持默认。

> 选择分组不要只看倍率。低倍率可能对应不同的速度或稳定性，建议先用短请求测试，再根据使用记录选择适合自己的分组。

## 四、下载和配置 CC Switch

[CC Switch](https://ccswitch.io/zh/download) 是用于管理 Claude、Codex 等 AI 编程工具配置的桌面工具。推荐先从官方地址下载安装，再选择一键导入或手动添加供应商。

### 从官网下载并安装

1. 打开 [CC Switch 官方下载页](https://ccswitch.io/zh/download)。
2. 根据自己的系统选择 Windows、macOS 或 Linux 版本。
3. 下载完成后运行安装包，按系统提示完成安装。
4. 启动 CC Switch；浏览器询问是否允许打开应用协议时，选择允许。

需要查看源码或发行版本时，可以访问 [CC Switch 官方 GitHub](https://github.com/farion1231/cc-switch)。

> 只从 `ccswitch.io` 或官方 GitHub 下载 CC Switch，不要使用来历不明的二次打包安装包。

### 一键导入 SSHZYU

安装并启动 CC Switch 后，回到 SSHZYU 的 API 密钥列表：

1. 点击密钥右侧的“导入到 CC Switch”。
2. 浏览器询问是否打开 CC Switch 时，选择允许打开。
3. 在 CC Switch 导入窗口中核对 API 请求地址为 `https://sshzyu.com/v1`。
4. 选择实际使用的应用，并确认导入。
5. 在 CC Switch 中启用 SSHZYU 配置，确认对应卡片显示为使用中。

![SSHZYU API 密钥列表中的导入到 CC Switch 操作](assets/站点内一键导入css-1.png)

*图 5：点击密钥行右侧的“导入到 CC Switch”。*

![CC Switch 确认导入供应商配置窗口](assets/站点内一键导入css-2.png)

*图 6：确认供应商名称、API 地址和打码后的 API 密钥，再点击“导入”。*

### 手动添加供应商

一键导入失败，或者需要自己控制模型名称时，可以在 CC Switch 中手动添加供应商。

![CC Switch 添加新供应商页面](assets/ccs自定义-1.png)

*图 7：在 CC Switch 中点击加号或“添加供应商”。*

| 字段 | 填写内容 |
| --- | --- |
| 供应商名称 | SSHZYU |
| 官网链接 | `https://sshzyu.com` |
| API Key | 复制 SSHZYU API 密钥页面中的下游密钥，不要填写上游 Key、登录密码或其他网站密钥 |
| API 请求地址 | `https://sshzyu.com/v1`，除非页面明确给出完整 URL，否则不要自行追加 `/chat/completions` |
| 默认模型 | 填写当前分组实际支持的完整模型 ID |

![CC Switch 添加新供应商的字段填写页面](assets/ccs自定义-2.png)

*图 8：API Key 必须填写；模型名称只作为示例，请使用当前分组支持的模型 ID。*

添加供应商后仍不能调用时，先检查三项：密钥是否有效、模型 ID 是否在该分组中、请求地址是否为 `https://sshzyu.com`。

### 一键导入没有反应

- 确认 CC Switch 已经安装并正在运行。
- 换用 Chrome 或 Edge 再点击一次。
- 浏览器出现“是否打开 CC Switch”时选择允许。
- 仍然失败时，使用上面的手动配置方法。

## 五、手动配置位置

如果没有使用 CC Switch，可以在 API 密钥列表中点击“使用密钥”，复制页面为当前密钥生成的配置。

Windows 常见配置位置：

```text
%USERPROFILE%\.codex\config.toml
%USERPROFILE%\.codex\auth.json
```

macOS 或 Linux 常见配置位置：

```text
~/.codex/config.toml
~/.codex/auth.json
```

不要把完整 API 密钥发给客服或放进截图。如果怀疑密钥泄露，请立即在 API 密钥页面禁用旧密钥并创建新密钥。

## 六、把 Claude 或其他模型配置到 Codex

Claude 能否在 Codex 中使用，取决于 SSHZYU 是否已经把它转换成 OpenAI Responses API 兼容接口。不能把 Anthropic 原生 API 地址直接填进 Codex。

推荐直接在 API 密钥列表点击“导入到 CC Switch”或“使用密钥”，使用页面为当前分组生成的配置。

### 先确认模型 ID

1. 进入 [API 密钥页面](https://sshzyu.com/keys)，确认密钥所属分组。
2. 查看该分组支持的模型列表。
3. 复制页面显示的完整模型 ID，不要自行简写，也不要照抄其他网站的名称。

教程中的 `填写后台显示的模型 ID` 只是占位符，必须替换为当前分组实际存在的模型。

### 通过 CC Switch 添加其他模型

1. 打开 CC Switch，点击添加新供应商。
2. 供应商名称填写 `SSHZYU`，官网链接填写 `https://sshzyu.com`。
3. API Key 粘贴 SSHZYU 当前分组的下游密钥。
4. API 请求地址填写 `https://sshzyu.com/v1`。
5. 把默认模型替换为当前分组实际支持的完整模型 ID。
6. 保存供应商，再把当前模型配置导入 Codex。
7. 启用 SSHZYU 配置，重启 Codex 后发送一条短消息测试。

### 手动编辑 config.toml

打开 `%USERPROFILE%\.codex\config.toml`，替换模型 ID 后写入以下配置：

```toml
model = "填写控制台显示的模型 ID"
model_provider = "sshzyu"

[model_providers.sshzyu]
name = "SSHZYU"
base_url = "https://sshzyu.com/v1"
env_key = "SSHZYU_API_KEY"
wire_api = "responses"
```

然后在当前 PowerShell 窗口临时设置密钥：

```powershell
$env:SSHZYU_API_KEY = "你的 SSHZYU API 密钥"
```

环境变量只在当前 PowerShell 窗口有效。不要把完整密钥写入公开脚本、截图或 GitHub。如果使用 CC Switch，优先让它管理密钥。

### 配置其他模型

其他模型的写法相同，只需要修改两个位置：

| 位置 | 修改内容 |
| --- | --- |
| `model` | 填写 SSHZYU 当前分组实际支持的模型 ID |
| `base_url` | 使用 SSHZYU 提供的 Responses 兼容入口；如果页面生成的配置不是 `/v1`，以页面结果为准 |

如果模型或上游只提供 Chat Completions 或 Anthropic 原生协议，而没有 Responses 兼容入口，Codex 可能无法使用。此时不要只改模型名，应先确认当前分组是否支持 Codex。

## 七、启动并完成首次测试

确认 CC Switch 中的 SSHZYU 配置已经启用，再启动 Codex，发送一条短消息：

```text
你好，请只回复：SSHZYU 配置成功
```

测试成功后，打开 [使用记录](https://sshzyu.com/usage)，确认刚才的请求已经出现。能看到请求记录和用户扣费，才算配置完成。

如果 Codex 仍然要求登录官方账户，通常是本地配置尚未生效。完全退出 Codex，确认 CC Switch 中 SSHZYU 显示使用中，再重新启动。

## 八、其他客户端调用

OpenAI 兼容客户端通常需要填写：

| 参数 | 值 |
| --- | --- |
| Base URL | `https://sshzyu.com/v1` |
| Chat Completions | `https://sshzyu.com/v1/chat/completions` |
| API Key | SSHZYU API 密钥页面创建的下游密钥 |
| Model | 当前分组支持的完整模型 ID |

```bash
curl https://sshzyu.com/v1/chat/completions \
  -H "Authorization: Bearer 你的 API 密钥" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "填写分组支持的模型名",
    "messages": [{"role": "user", "content": "你好，请只回复：调用成功"}]
  }'
```

如果客户端要求填写 `/v1`，按客户端字段说明填写。不要把 `/chat/completions` 填进 Base URL。

### PowerShell 示例

Windows PowerShell 不能直接粘贴上面的 bash curl（单引号 JSON 会报错），用这个版本：

```powershell
$env:SSHZYU_API_KEY = "你的 SSHZYU API 密钥"
$body = @{
    model = "填写分组支持的模型名"
    messages = @(@{ role = "user"; content = "你好，请只回复：调用成功" })
} | ConvertTo-Json -Depth 10
Invoke-RestMethod -Method Post -Uri "https://sshzyu.com/v1/chat/completions" `
    -Headers @{ Authorization = "Bearer $env:SSHZYU_API_KEY" } `
    -ContentType "application/json; charset=utf-8" `
    -Body ([Text.Encoding]::UTF8.GetBytes($body))
```

### Python 示例

```python
import os
from openai import OpenAI

client = OpenAI(
    base_url="https://sshzyu.com/v1",
    api_key=os.environ["SSHZYU_API_KEY"],
)
resp = client.chat.completions.create(
    model="填写分组支持的模型名",
    messages=[{"role": "user", "content": "你好，请只回复：调用成功"}],
)
print(resp.choices[0].message.content)
```

流式输出把 `stream=True` 打开，逐块读取：

```python
stream = client.chat.completions.create(
    model="填写分组支持的模型名",
    messages=[{"role": "user", "content": "写一首短诗"}],
    stream=True,
)
for chunk in stream:
    print(chunk.choices[0].delta.content or "", end="")
```

### 查询可用模型

不确定模型 ID 时，先查当前密钥可见的模型（不计费）：

```bash
curl https://sshzyu.com/v1/models \
  -H "Authorization: Bearer 你的 API 密钥"
```




### Claude Code / Anthropic 原生接入

Claude 分组（Kiro、CCMAX 等）支持 Anthropic 原生协议，Claude Code 可直连。注意地址**不带 `/v1`**：

```bash
export ANTHROPIC_BASE_URL="https://sshzyu.com"
export ANTHROPIC_AUTH_TOKEN="你的 SSHZYU API 密钥"
claude
```

Windows PowerShell：

```powershell
$env:ANTHROPIC_BASE_URL = "https://sshzyu.com"
$env:ANTHROPIC_AUTH_TOKEN = "你的 SSHZYU API 密钥"
claude
```

也可以用 CC Switch 一键导入 Claude 配置，Claude Code 地址为 `https://sshzyu.com`，不带 `/v1`。模型 ID 以当前分组支持列表为准。

直接调 Anthropic Messages 接口：

```bash
curl https://sshzyu.com/v1/messages \
  -H "x-api-key: 你的 API 密钥" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "填写分组支持的 Claude 模型 ID",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "你好，请只回复：调用成功"}]
  }'
```

### 接入 NewMax

[NewMax](https://newmax.cc/download) 支持添加自定义提供商。SSHZYU 可以作为 OpenAI 兼容接口接入。

1. 打开 NewMax，点击侧栏底部头像，再进入“设置”。
2. 点击左侧“模型”，再点击“添加提供商”。
3. 供应商类型选择 OpenAI（兼容）。
4. 填入 Base URL、API Key 和模型，点击“测试连接”。
5. 保存后回到对话，在模型选择器中选择 SSHZYU 模型。

| 字段 | 值 |
| --- | --- |
| 供应商类型 | OpenAI（兼容） |
| Base URL | `https://sshzyu.com/v1` |
| API Key | SSHZYU API 密钥页面创建的下游密钥 |
| 模型 | 当前分组实际支持的模型 ID |

![NewMax 添加自定义提供商并测试连接](assets/newmax导入-1.png)

*图 9：在 NewMax 中添加自定义 OpenAI 兼容提供商。*

![NewMax 填写 API 地址、密钥和模型](assets/newmax导入-2.png)

*图 10：API 地址、API Key 和模型都按当前 SSHZYU 控制台显示填写。*

如果已经在 CC Switch 中添加 SSHZYU，也可以在 NewMax 的“添加模型”页面选择“从 CC Switch 导入”，让 NewMax 自动带入 Base URL、API Key 和模型列表。

### 安装 SSHZYU 媒体 Skill

安装方法已移到独立章节 [Skills](/docs/#skills)，一键安装提示词、手动安装和安装后验证都在那里。

## 九、查看 Token 和扣费

进入 [使用记录](https://sshzyu.com/usage)，查看每一次请求的模型、端点、分组、Token、费用、延迟和时间。

| 字段 | 含义 |
| --- | --- |
| 输入 Token | 发送给模型的提示词、历史上下文和工具结果 |
| 输出 Token | 模型生成的回答 |
| 缓存 Token | 复用上下文时产生的缓存用量，具体以页面记录为准 |
| 倍率 | 该请求使用的分组倍率 |
| 用户扣费 | 该笔请求最终从账户余额扣除的金额 |

页面金额可能经过小数位显示处理。余额和该笔使用记录中的最终扣费，是判断实际消耗的依据。

## 十、常见报错

| HTTP 状态 | 常见含义 | 排查方向 |
| --- | --- | --- |
| `400` | 请求格式错误 | 检查请求体、必填字段和接口地址 |
| `401` | 认证失败 | 检查 API Key、`Bearer` 前缀和密钥状态 |
| `402` | 余额不足 | 到控制台确认余额并完成充值 |
| `403` | 权限不足 | 检查分组、模型权限和接口类型 |
| `404` | 资源不存在 | 检查 URL、模型 ID 和查询任务使用的密钥 |
| `429` | 频率或并发受限 | 停止重复请求，降低频率后再试 |
| `500` / `502` / `503` | 服务或上游暂时异常 | 稍后重试，并记录错误信息 |

### 401、Unauthorized 或 `invalid_api_key`

- 确认使用的是 SSHZYU 的下游 API 密钥，而不是上游 Key。
- 在 API 密钥页面确认密钥状态为活跃，必要时重新创建并配置。
- 如果密钥曾经发给别人，立即禁用旧密钥。

### 余额不足或无法继续调用

- 检查账号余额。
- 检查 API 密钥是否设置了额度上限，以及额度是否用完。
- 充值后刷新页面，再发送一条短请求测试。

### 429、请求过多或并发已满

- 等待正在运行的请求结束后再试。
- 不要同时开启过多任务。
- 检查当前分组的并发、速率和模型说明。

### 模型不可用或 model not supported

- 回到 API 密钥页面，确认当前分组支持的模型。
- 不要照抄其他网站或其他分组的模型名。
- 切换分组后，重新生成或检查客户端配置。

### 超时或长时间没有首字

- 先发送一句简短测试语句，排除上下文过大的问题。
- 检查本地网络和可能冲突的代理规则。
- 记录发生时间、报错文字和所选分组，到 QQ 群 `565037127` 反馈。


## 常见问题（FAQ）

**充值后余额没更新？** 刷新页面；仍没有就保留订单号和支付截图，到 QQ 群 `565037127` 联系管理员。

**选哪个分组？** 先看[分组、倍率与代表模型](#分组倍率与代表模型)：价格优先选特惠，速度稳定选高速，Claude 选 Kiro/CCMAX，国产模型选国模聚合。先小额测试再定。

**Claude Code 能直连吗？** 能，见「Claude Code / Anthropic 原生接入」，地址不带 `/v1`。

**Base URL 到底带不带 /v1？** 看[Base URL 对照表](#base-url-对照表)，OpenAI 兼容带 `/v1`，Anthropic 原生和 CC Switch 不带。

**402 是什么？** 余额不足，充值后重试；也检查密钥额度上限是否用完。

**Skills 怎么安装？** 见 [Skills](/docs/#skills) 章节，复制一键安装提示词发给你的 AI 工具即可。

**模型 ID 在哪看？** 模型广场、创建密钥页面，或 `GET /v1/models` 查询当前密钥可见模型。

## 十一、密钥安全建议

- 一个设备或一个用途使用一个独立密钥，方便排查和停用。
- 测试密钥设置小额度，确认稳定后再调整。
- 不要在聊天、截图、视频、直播或公开代码仓库中展示完整密钥。
- 怀疑泄露时立即禁用旧密钥并创建新密钥。
- 定期检查使用记录，发现异常消费及时处理。

## 十二、加入 SSHZYU 用户群

遇到配置、模型或调用问题，可以加入 SSHZYU 用户群查看通知并交流。QQ 群号：`565037127`。

![SSHZYU 用户群二维码，群号 565037127](assets/qq-group-565037127.jpg)

*图 11：SSHZYU 用户群二维码，群号 565037127。*

咨询时请提供报错文字、发生时间和所选分组；不要发送完整 API 密钥、密码或个人隐私信息。

## 十三、完成检查

- 已注册并登录 SSHZYU。
- 余额足够完成一次小额测试。
- 已创建 API 密钥并选择分组。
- CC Switch 或客户端已经使用 `https://sshzyu.com`。
- 测试消息可以正常返回。
- 使用记录中可以看到请求和最终扣费。
- 完整 API 密钥没有发送给任何人。
