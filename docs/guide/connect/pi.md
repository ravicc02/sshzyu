---
title: pi
---

# pi

极简终端编程智能体，可通过 CC Switch 或 magpie 一键导入，或在模型配置里加一个时雨API 服务商。[前往官网 ↗](https://pi.dev)

## 1. 安装

**npm**

```bash
npm install -g @mariozechner/pi-coding-agent
```

**pnpm**

```bash
pnpm add -g @mariozechner/pi-coding-agent
```

**yarn**

```bash
yarn global add @mariozechner/pi-coding-agent
```

**bun**

```bash
bun add -g @mariozechner/pi-coding-agent
```

任选一种方式安装，装完运行 `pi --version` 验证。

## 2. 接入时雨API

打开控制台的 [pi 接入页](https://sshzyu.com/connect/pi)，选择已创建的密钥，用 CC Switch 或 magpie 一键导入。没有密钥先到 [API 密钥](https://sshzyu.com/keys) 创建。

### 或手动配置

不用导入工具时，把下面配置写入 `~/.pi/agent/models.json`。

**models.json**

```json
{
  "providers": {
    "shiyu": {
      "baseUrl": "https://sshzyu.com/v1",
      "apiKey": "sk-在这里填你的密钥",
      "api": "openai-responses",
      "models": [
        { "id": "claude-sonnet-4-5", "contextWindow": 200000, "maxTokens": 64000 },
        { "id": "gpt-6.3-astra", "contextWindow": 400000, "maxTokens": 128000 }
      ]
    }
  }
}
```

- 保存后运行 `pi`，用 `/model` 选择时雨API 的模型。
- 模型列表按密钥所绑分组的可用范围增减。

## 3. 启动

新开终端，在项目目录里运行，再用 `/model` 选择时雨API 的模型：

```bash
pi
```
