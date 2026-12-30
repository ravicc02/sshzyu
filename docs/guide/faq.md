---
title: 常见问题
---

# 常见问题

## 填了地址还是 404

Base URL 只填到 `/v1`，不要带 `/chat/completions`。Anthropic 原生客户端填 `https://sshzyu.com` 不带 `/v1`。对照表见[模型与价格](/guide/pricing#base-url)。

## 401 invalid_api_key

确认用的是时雨API控制台创建的密钥、状态活跃，请求头是 `Authorization: Bearer <密钥>`。

## 模型不可用 / 404 model

密钥所属分组不支持这个模型。回控制台看分组模型列表，或换分组重新建密钥。

## 扣费怎么算

官方价 × 分组倍率。每笔请求的模型、Token、倍率和扣费在[使用记录](https://sshzyu.com/usage)可查。

## 首字很慢

先发短消息排除上下文过大；长上下文选高缓存分组；限时免费 Fast 分组带 `service_tier: "priority"` 可走快速档且不额外收费。

## 充值没到账

保留订单号和支付截图，到 QQ 群 `565037127` 联系管理员。
