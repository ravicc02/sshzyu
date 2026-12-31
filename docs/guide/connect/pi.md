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

先在 [API 密钥](https://sshzyu.com/keys) 创建一把密钥，然后点下面任意一个导入，浏览器询问是否打开时选择允许，导入后在工具里把密钥填上并启用时雨API。

- [导入到 CC Switch](ccswitch://v1/import?resource=provider&app=pi&name=%E6%97%B6%E9%9B%A8API&homepage=https%3A%2F%2Fsshzyu.com&endpoint=https%3A%2F%2Fsshzyu.com%2Fv1&model=claude-sonnet-4-5&configFormat=json&usageEnabled=true&usageScript=KHsKICAgIHJlcXVlc3Q6IHsKICAgICAgdXJsOiAie3tiYXNlVXJsfX0iLnJlcGxhY2UoL1wvKyQvLCAiIikucmVwbGFjZSgvXC92MSQvLCAiIikgKyAiL3YxL3VzYWdlIiwKICAgICAgbWV0aG9kOiAiR0VUIiwKICAgICAgaGVhZGVyczogeyAiQXV0aG9yaXphdGlvbiI6ICJCZWFyZXIge3thcGlLZXl9fSIgfQogICAgfSwKICAgIGV4dHJhY3RvcjogZnVuY3Rpb24ocmVzcG9uc2UpIHsKICAgICAgY29uc3QgcmVtYWluaW5nID0gcmVzcG9uc2U%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8ucXVvdGE%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8uYmFsYW5jZTsKICAgICAgY29uc3QgdW5pdCA9IHJlc3BvbnNlPy51bml0ID8%2FIHJlc3BvbnNlPy5xdW90YT8udW5pdCA%2FPyAiVVNEIjsKICAgICAgcmV0dXJuIHsKICAgICAgICBpc1ZhbGlkOiByZXNwb25zZT8uaXNfYWN0aXZlID8%2FIHJlc3BvbnNlPy5pc1ZhbGlkID8%2FIHRydWUsCiAgICAgICAgcmVtYWluaW5nLAogICAgICAgIHVuaXQKICAgICAgfTsKICAgIH0KICB9KQ%3D%3D&usageAutoInterval=30&apiFormat=openai_responses)
- [导入到 magpie](magpie://import?name=%E6%97%B6%E9%9B%A8API&baseUrl=https%3A%2F%2Fsshzyu.com&homepage=https%3A%2F%2Fsshzyu.com&endpoints=claude%2Ccodex%2Cgemini%2Cchat%2Cembeddings&agents=pi)

还没有工具：[下载 CC Switch](https://github.com/farion1231/cc-switch/releases/latest) · [下载 magpie](https://github.com/magpie-ai/magpie/releases/latest)。导入没反应时，确认工具已安装并运行，换 Chrome 或 Edge 再点一次。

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
