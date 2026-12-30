---
title: Models 与用量
---

# Models 与用量

| 接口 | 说明 |
| --- | --- |
| `GET /v1/models` | 当前密钥分组可用模型列表 |
| `GET /v1/usage` | 当前密钥用量 |
| `GET /v1/sub2api/billing` | 当前密钥分组与倍率 |

```bash
curl https://sshzyu.com/v1/models -H "Authorization: Bearer $SSHZYU_API_KEY"
```
