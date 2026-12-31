---
title: 快速开始
---

# 快速开始

时雨API 提供统一的 AI API 接入入口。注册、充值、创建 API 密钥、配置客户端，四步接通。

> 文档更新：2026-12-31。分组、倍率与价格以控制台创建密钥页面和模型广场为准。

## 1. 注册并登录

打开[注册页](https://sshzyu.com/register)完成注册和邮箱验证，再到[登录页](https://sshzyu.com/login)登录。

![注册页](assets/register.png)

![登录页](assets/login.png)

## 2. 充值

登录后从侧边栏进入「充值中心」完成充值。首次使用先小额充值测试。

![时雨API 充值中心](assets/recharge-center.png)

*点击侧边栏的「充值中心」，在充值页选择余额商品；页面没加载出来时点右上角「新窗口打开」。*

支付成功但余额没更新时，保留订单号和支付截图，到 QQ 群 `565037127` 联系管理员。

## 3. 创建 API 密钥

打开 [API 密钥页面](https://sshzyu.com/keys)，点击右上角「创建密钥」。

![API 密钥页面](assets/create-key-entry.png)

![创建密钥弹窗](assets/create-key-dialog.png)

- **名称**：填容易识别的名称，如 `我的 Codex`。
- **分组**：按模型、倍率、速度选，见[分组、倍率与 Base URL](/api/groups/)。
- **自定义密钥 / IP 限制**：保持关闭。
- **额度限制**：测试时设小额度；`0` 表示不限制。
- **速率限制和有效期**：保持默认。

## 4. 配置客户端并测试

推荐用 [CC Switch](https://ccswitch.io/zh/download) 一键导入：在 API 密钥列表点击「导入到 CC Switch」，核对 API 请求地址为 `https://sshzyu.com/v1`，启用 时雨API 配置。其他 Agent 见[CC Switch 接入](/guide/connect/cc-switch)，代码调用见[调用示例](/api/examples/)。

配置后发送一条短消息测试：

```text
你好，请只回复：时雨API 配置成功
```

![CC Switch 接入页](assets/connect-cc-switch.png)

然后打开[使用记录](https://sshzyu.com/usage)，能看到请求和扣费即接通。

![使用记录](assets/usage.png)

## 其他章节

- [生图](/image/)：图片生成与编辑接口
- [视频](/video/)：异步视频任务接口
- [Skills](/skills/)：媒体 Skill 套件安装
