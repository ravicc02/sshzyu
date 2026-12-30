---
title: 视频
---

# 视频

时雨API Video API 提供 OpenAI 兼容的异步视频接口：先创建任务，再查询状态，完成后下载。异步指提交后先拿到任务 ID、稍后再查结果。

> 视频任务创建会产生费用。提交超时或返回 5xx 时，先查询原任务，重复创建会重复扣费。

## 1. 接入信息

接口地址和鉴权方式。

| 项目 | 值 |
| --- | --- |
| Base URL | `https://sshzyu.com/v1` |
| 鉴权方式 | `Authorization: Bearer <你的 API 密钥>` |
| 创建接口 | `POST /v1/videos` |
| 查询接口 | `GET /v1/videos/{id}` |
| 下载接口 | `GET /v1/videos/{id}/content` |
| 管理入口 | [API 密钥](https://sshzyu.com/keys) |
| 模型价格 | [模型广场](https://sshzyu.com/model-plaza) |

客户端会自动补 `/v1` 时，只填写 `https://sshzyu.com`。

所有请求使用 UTF-8 JSON。任务 ID 使用 时雨API 返回的 `id`。

## 2. 接口总览

五个接口：查模型、创建、查询、下载。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/v1/models` | 查询当前 API 密钥可见的模型 |
| `POST` | `/v1/videos` | 创建视频任务 |
| `POST` | `/v1/videos/generations` | 创建视频任务的兼容别名 |
| `GET` | `/v1/videos/{id}` | 查询原任务状态 |
| `GET` | `/v1/videos/{id}/content` | 下载已完成视频 |

`GET /v1/models` 不计费。创建、查询、下载使用同一个账号的 API 密钥。

## 3. 首次连接

先在当前终端设置 API 密钥，再查一次可用模型验证连通。

### 3.1 PowerShell

```powershell
$base = 'https://sshzyu.com/v1'
$apiKey = $env:SSHZYU_API_KEY
if (-not $apiKey) { throw '请先设置当前进程的 SSHZYU_API_KEY' }

$headers = @{ Authorization = "Bearer $apiKey" }
$models = Invoke-RestMethod -Method Get -Uri "$base/models" -Headers $headers
$models.data | Select-Object id
```

### 3.2 curl

```bash
curl --fail-with-body https://sshzyu.com/v1/models \
  -H "Authorization: Bearer $SSHZYU_API_KEY"
```

## 4. 创建视频任务

提交提示词和参数，拿到任务 ID。

### 4.1 请求示例

```json
{
  "model": "grok-imagine-video-1.5",
  "prompt": "一只小猫沿着海边慢慢走动，镜头稳定，自然光",
  "seconds": 5,
  "resolution": "720p",
  "aspect_ratio": "16:9"
}
```

```powershell
$videoBody = @{
    model = 'grok-imagine-video-1.5'
    prompt = '一只小猫沿着海边慢慢走动，镜头稳定，自然光'
    seconds = 5
    resolution = '720p'
    aspect_ratio = '16:9'
} | ConvertTo-Json -Depth 10

# 创建请求只执行一次，不要为超时或 5xx 自动重发。
$video = Invoke-RestMethod -Method Post -Uri "$base/videos" `
    -Headers $headers -ContentType 'application/json; charset=utf-8' `
    -Body ([Text.Encoding]::UTF8.GetBytes($videoBody)) -TimeoutSec 600

$taskId = $video.id
if (-not $taskId) { throw '没有取得任务 id，请保留原请求和响应' }
$video
```

创建成功返回 HTTP 200 和任务 ID，视频生成进度看 `status`：

```json
{
  "id": "task_example",
  "object": "video",
  "model": "grok-imagine-video-1.5",
  "status": "queued",
  "progress": 0,
  "created_at": 1792458000
}
```

请立即保存：

- 时雨API 任务 `id`
- 原请求 JSON
- 提交时间和时区
- 响应中的请求 ID

### 4.2 通用字段

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `model` | 是 | 当前 API 密钥可用的精确模型名 |
| `prompt` | 是 | 视频描述 |
| `seconds` | 视模型 | 正整数生成秒数 |
| `duration` | 视模型 | `seconds` 的同义字段，同时填写时必须一致 |
| `resolution` | 视模型 | 输出分辨率档位 |
| `aspect_ratio` | 否 | 输出画幅 |
| `image_urls` | 否 | 参考图片公网 HTTPS 直链 |
| `video_urls` | 否 | 参考视频公网 HTTPS 直链 |
| `audio_urls` | 否 | 参考音频公网 HTTPS 直链 |
| `references` | 否 | 带 `type`、`role`、`url` 的参考素材结构 |

参考素材用可公网直链下载的 URL。

## 5. 查询任务

按任务 ID 轮询生成状态。

```powershell
$escapedTaskId = [Uri]::EscapeDataString([string]$taskId)
$status = Invoke-RestMethod -Method Get -Uri "$base/videos/$escapedTaskId" `
    -Headers $headers -TimeoutSec 120
$status
```

建议间隔 3 至 5 秒查询，`progress` 为完成百分比。

| 状态 | 含义 | 客户端处理 |
| --- | --- | --- |
| `queued` | 已排队 | 继续查询原任务 |
| `in_progress` | 生成中 | 继续查询原任务 |
| `completed` | 已完成 | 下载原任务成片 |
| `failed` | 失败终态 | 保留错误和任务 ID |
| 未知状态 | 无法识别 | 停止自动处理并交管理员核查 |

## 6. 下载视频

任务完成后通过内容接口下载成片。

```powershell
if ($status.status -eq 'completed') {
    Invoke-WebRequest -Method Get -Uri "$base/videos/$escapedTaskId/content" `
        -Headers $headers -OutFile './generated-video.mp4' -TimeoutSec 900
}
```

```bash
curl --fail-with-body --location \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  "https://sshzyu.com/v1/videos/$TASK_ID/content" \
  --output generated-video.mp4
```

下载接口可能返回：

| 响应 | 处理 |
| --- | --- |
| `307` | 跟随 `Location` 到临时签名地址 |
| `200` | 直接读取完整文件 |
| `206` | 按 `Content-Range` 读取分段 |
| `4xx` / `5xx` | 核对任务归属、状态和签名有效期 |

API 密钥只发送给 `sshzyu.com`。

分段下载时保留客户端 `Range`，按 `206` 响应拼接分段。

查询响应带 `download_url` 时，可直接请求该地址下载。

## 7. 视频模型与参数

视频分两个分组，创建 API 密钥时选对应分组。可用模型用 `GET /v1/models` 查询。

### Seedance 分组（1x）

按条计费，每条成功任务收固定费用：

| 模型 | 价格 |
| --- | ---: |
| `seedance-2.0-fast-903` | `$2.00/条` |
| `seedance-2.0-903` | `$3.70/条` |
| `seedance-2.0-933` | `$4.00/条` |
| `seedance-2.5` | `$6.00/条` |

### grok-video 分组（1x）

| 模型 | 分辨率 | 价格 |
| --- | --- | ---: |
| `grok-imagine-video-1.5` | 480p / 720p / 1080p | `$0.20/秒` |

示例：`grok-imagine-video-1.5`、720p、5 秒，费用 $1.00。

```json
{
  "model": "grok-imagine-video-1.5",
  "prompt": "一只小猫沿着海边慢慢走动，镜头稳定，自然光",
  "seconds": 5,
  "resolution": "720p",
  "aspect_ratio": "16:9"
}
```

参考素材用 `image_urls`、`video_urls`、`audio_urls`，或 `references` 结构：

```json
{
  "model": "grok-imagine-video-1.5",
  "prompt": "参考图片中的角色在海边缓慢行走",
  "seconds": 5,
  "resolution": "720p",
  "references": [
    {
      "type": "image",
      "role": "reference",
      "url": "https://your-domain.example/reference.png"
    }
  ]
}
```

`your-domain.example` 替换为你自己可公网直链下载的素材地址。各模型支持的时长、画幅和素材上限以控制台和模型广场为准。

## 8. 失败与重试

幂等指同一任务重试不重复扣费；视频创建没有幂等去重，以下情况先查原任务：

- HTTP 429
- HTTP 502 或 504
- 网络超时
- 客户端连接断开
- 已取得任务 ID 但查询失败
- 上游返回任务提交结果不明

先保存原请求、请求时间、请求 ID 和任务 ID，再查询原任务或联系管理员。

| HTTP 状态 | 常见含义 | 客户端处理 |
| --- | --- | --- |
| `400` | 模型、参数或素材不支持 | 修改参数后再提交 |
| `401` | API 密钥无效或缺少鉴权 | 检查 Authorization |
| `403` | API 密钥权限、模型范围或余额不足 | 检查 API 密钥、分组和余额 |
| `404` | 任务不存在或不属于当前 API 密钥 | 使用原 API 密钥和正确任务 ID |
| `429` | 限流 | 延后查询，不自动重建任务 |
| `502` / `503` / `504` | 上游或调度暂不可用 | 保留原请求并核查任务 |
