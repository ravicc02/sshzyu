---
title: 生图
---

# 生图

时雨API 生图接口兼容 OpenAI Images API。客户端可以提交文本生成图片，也可以用参考图完成改图、风格迁移和局部重绘。

> 生图请求会产生费用。提交前先确认当前 API 密钥所属分组、模型权限和模型广场价卡。

## 1. 接入信息

接口地址和鉴权方式。

| 项目 | 值 |
| --- | --- |
| Base URL | `https://sshzyu.com/v1` |
| 图片生成 | `POST /v1/images/generations` |
| 图片编辑 | `POST /v1/images/edits` |
| 异步生成 | `POST /v1/images/generations/async` |
| 异步编辑 | `POST /v1/images/edits/async` |
| 查询任务 | `GET /v1/images/tasks/{task_id}` |
| 鉴权方式 | `Authorization: Bearer <你的 API 密钥>` |
| 密钥入口 | [API 密钥](https://sshzyu.com/keys) |
| 模型价格 | [模型广场](https://sshzyu.com/model-plaza) |

异步指提交后先拿到任务 ID、稍后再查结果。异步入口返回 `404` 和 `async image tasks are not enabled` 时，改用同步接口。

## 2. 生图模型

可用分组、模型和参考价。

生图分组：Web 生图 (超分) 1x、124K 生图组 全分辨率 1x、seedream 1x、nano-banana 生图组 1x。超分指生成后放大提升清晰度；124K 指支持 1K、2K、4K 分辨率档。创建 API 密钥时选生图分组。

各分组可用模型和单张价格：

| 分组 | 模型 | 价格 |
| --- | --- | ---: |
| Web 生图 (超分) | `gpt-image-2`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst`、`gpt-image-2.6-flare`、`gpt-image-2.6-sunburst` | `$0.05/张` |
| 124K 生图组 全分辨率 | `gpt-image-2`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst` | `$0.17/张` |
| nano-banana 生图组 | `gemini-3-pro-image-preview`、`gemini-3.1-flash-image-preview`、`nano-banana-2.1` | `$0.10/张` |
| seedream | `seedream-5.5`、`seedream-5.0-pro`、`seedream-5.5-b` | `$0.10/张` |

价格单位为 USD，最终费用 = 单张价格 × 分组倍率（见第 9 节），结算以使用记录为准。

可用模型用 `GET /v1/models` 查询。

## 3. 图片生成

文生图的请求体、PowerShell 和 curl 示例。

### 3.1 请求示例

```json
{
  "model": "gemini-3-pro-image-preview",
  "prompt": "一只白色纸船放在蓝色桌面上，柔和侧光，极简摄影",
  "resolution": "1K",
  "size": "1:1",
  "quality": "high",
  "n": 1
}
```

### 3.2 PowerShell

```powershell
$base = 'https://sshzyu.com/v1'
$apiKey = $env:SSHZYU_API_KEY
if (-not $apiKey) { throw '请先设置 SSHZYU_API_KEY' }

$idempotencyKey = [guid]::NewGuid().ToString()
$body = @{
    model = 'gemini-3-pro-image-preview'
    prompt = '一只白色纸船放在蓝色桌面上，柔和侧光，极简摄影'
    resolution = '1K'
    size = '1:1'
    quality = 'high'
    n = 1
} | ConvertTo-Json -Depth 10

$result = Invoke-RestMethod -Method Post -Uri "$base/images/generations" `
    -Headers @{
        Authorization = "Bearer $apiKey"
        'Idempotency-Key' = $idempotencyKey
    } `
    -ContentType 'application/json; charset=utf-8' `
    -Body ([Text.Encoding]::UTF8.GetBytes($body)) `
    -TimeoutSec 600

$result
```

### 3.3 curl

```bash
curl --fail-with-body https://sshzyu.com/v1/images/generations \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: image-$(date +%s)-001" \
  -d '{
    "model": "gemini-3-pro-image-preview",
    "prompt": "一只白色纸船放在蓝色桌面上，柔和侧光，极简摄影",
    "resolution": "1K",
    "size": "1:1",
    "quality": "high",
    "n": 1
  }'
```

每次新任务使用新的 `Idempotency-Key`。成功响应为 OpenAI 兼容 JSON，图片在 `data[0].url` 或 `data[0].b64_json`：

```json
{
  "created": 1792458000,
  "data": [{ "url": "https://.../generated.png" }]
}
```

## 4. 图片编辑

带参考图改图、换背景、局部重绘。

图片编辑使用 `POST /v1/images/edits`，请求类型通常为 `multipart/form-data`。

```bash
curl --fail-with-body https://sshzyu.com/v1/images/edits \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Idempotency-Key: edit-$(date +%s)-001" \
  -F "model=gemini-3-pro-image-preview" \
  -F "prompt=保留主体，把背景改为浅灰色摄影棚" \
  -F "resolution=2K" \
  -F "size=1:1" \
  -F "quality=high" \
  -F "image=@./input.png"
```

参考图用本地文件上传，或用可公网直链下载的 URL。

## 5. 参数说明

生成和编辑共用的参数。

| 参数 | 可选值 | 说明 |
| --- | --- | --- |
| `model` | 当前 API 密钥可见的生图模型 | 使用精确模型 ID |
| `prompt` | 文本 | 描述主体、构图、光线和风格 |
| `resolution` | `1K`、`2K`、`4K` | 默认 `1K` |
| `size` | `1:1`、`3:2`、`2:3`、`4:3`、`3:4`、`16:9`、`9:16` | 也可使用像素尺寸 `WxH` |
| `quality` | `low`、`medium`、`high`、`auto` | 质量越高，耗时和失败概率通常越高 |
| `n` | `1` | 当前每次请求生成一张 |

`resolution` 表示清晰度档位，`size` 表示画幅或像素尺寸。

## 6. 参考图限制

参考图的数量和体积上限。

| 项目 | 限制 |
| --- | --- |
| JSON 请求中的 `images` | 最多 4 个 Data URL |
| 单张参考图解码后 | 不超过 `10 MiB` |
| 全部参考图解码后 | 不超过 `20 MiB` |
| 完整请求体 | 不超过 `28 MiB` |
| `Idempotency-Key` | 最长 255 个字符 |

Base64 编码会让图片体积变大，实际可用尺寸按编码后的体积计算。

## 7. 幂等与异步恢复

幂等指同一任务重试时不重复建任务、不重复扣费，靠 `Idempotency-Key` 识别。推荐格式：

```text
<业务名>-<任务唯一值>-<序号>
```

例如：

```text
product-cover-20261110-001
```

同一个业务任务重试时继续使用原键；新任务用新键。

需要异步执行时使用 `/async` 入口：

```json
{
  "model": "nano-banana-2.1",
  "prompt": "蓝色背景上的白色陶瓷杯，电商主图",
  "resolution": "2K",
  "size": "1:1",
  "quality": "high",
  "n": 1
}
```

```powershell
$task = Invoke-RestMethod -Method Post -Uri "$base/images/generations/async" `
    -Headers @{
        Authorization = "Bearer $apiKey"
        'Idempotency-Key' = $idempotencyKey
    } `
    -ContentType 'application/json; charset=utf-8' `
    -Body ([Text.Encoding]::UTF8.GetBytes($body))

$task.id
$task.poll_url
```

异步提交成功通常返回 `202 Accepted`。按响应中的 `poll_url` 查询，没有 `poll_url` 时使用：

```text
GET /v1/images/tasks/{task_id}
```

任务进入 `processing` 时，按 `Retry-After` 延后查询。进入 `completed` 后读取结果；进入 `failed` 后保存错误并结束。

异步任务使用独立 `/async` 入口，按响应中的 `poll_url` 查询。

## 8. 下载与结果格式

从响应中读取图片 URL、Base64 内容或 Data URL（`data:image/png;base64,<图片数据>`），及时下载保存。

## 9. 计费说明

单次价格和扣费公式。

单张价格按分组：Web 生图 (超分) `$0.05/张`、124K 生图组 `$0.17/张`、nano-banana 生图组和 seedream `$0.10/张`。

```text
最终费用 = 单张价格 × 分组倍率 × 实际生成次数
```

当前 `n` 固定为 `1`。

## 10. 错误处理

按状态码处理失败请求。

| HTTP 状态 | 常见含义 | 客户端处理 |
| --- | --- | --- |
| `400` | 参数、图片格式或尺寸不合法 | 修改请求，不自动重试 |
| `401` | API 密钥缺失或无效 | 检查 Bearer 鉴权 |
| `403` | 分组未开启生图或权限不足 | 检查 API 密钥、分组和生图开关 |
| `404` | 模型或异步任务不存在 | 检查模型 ID 和任务归属 |
| `409` | 幂等键冲突或任务状态冲突 | 查询原任务，不换键重发 |
| `413` | 请求体或参考图超过限制 | 压缩图片并重试原业务任务 |
| `429` | 频率或图片并发受限 | 延后重试，保留原幂等键 |
| `502` / `503` / `504` | 上游或任务服务暂时异常 | 保留任务 ID 与请求 ID |

收到超时、`502` 或 `504` 时，先查询是否已经取得任务 ID，再决定下一步。
