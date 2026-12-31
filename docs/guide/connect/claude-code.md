---
title: Claude Code / Desktop
---

# Claude Code / Desktop

终端编程智能体，模型走 Anthropic 原生接口。把端点指向时雨API 后即可使用 Claude 系列模型，按量计费。[前往官网 ↗](https://code.claude.com/docs)

## 1. 安装

**macOS / Linux**

```bash
curl -fsSL https://claude.ai/install.sh | bash
```

**Windows PowerShell**

```bash
irm https://claude.ai/install.ps1 | iex
```

**Windows CMD**

```bash
curl -fsSL https://claude.ai/install.cmd -o install.cmd && install.cmd
```

**Homebrew**

```bash
brew install --cask claude-code
```

**npm（已弃用）**

```bash
npm install -g @anthropic-ai/claude-code
```

任选一种方式安装，装完运行 `claude --version` 能看到版本号即可。桌面版到 [claude.com/download](https://claude.com/download) 下载 macOS / Windows 安装包。

## 2. 接入时雨API

先在 [API 密钥](https://sshzyu.com/keys) 创建一把密钥，然后点下面任意一个导入，浏览器询问是否打开时选择允许，导入后在工具里把密钥填上并启用时雨API。

- [导入到 CC Switch](ccswitch://v1/import?resource=provider&app=claude&name=%E6%97%B6%E9%9B%A8API&homepage=https%3A%2F%2Fsshzyu.com&endpoint=https%3A%2F%2Fsshzyu.com&model=claude-sonnet-4-5&configFormat=json&usageEnabled=true&usageScript=KHsKICAgIHJlcXVlc3Q6IHsKICAgICAgdXJsOiAie3tiYXNlVXJsfX0iLnJlcGxhY2UoL1wvKyQvLCAiIikucmVwbGFjZSgvXC92MSQvLCAiIikgKyAiL3YxL3VzYWdlIiwKICAgICAgbWV0aG9kOiAiR0VUIiwKICAgICAgaGVhZGVyczogeyAiQXV0aG9yaXphdGlvbiI6ICJCZWFyZXIge3thcGlLZXl9fSIgfQogICAgfSwKICAgIGV4dHJhY3RvcjogZnVuY3Rpb24ocmVzcG9uc2UpIHsKICAgICAgY29uc3QgcmVtYWluaW5nID0gcmVzcG9uc2U%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8ucXVvdGE%2FLnJlbWFpbmluZyA%2FPyByZXNwb25zZT8uYmFsYW5jZTsKICAgICAgY29uc3QgdW5pdCA9IHJlc3BvbnNlPy51bml0ID8%2FIHJlc3BvbnNlPy5xdW90YT8udW5pdCA%2FPyAiVVNEIjsKICAgICAgcmV0dXJuIHsKICAgICAgICBpc1ZhbGlkOiByZXNwb25zZT8uaXNfYWN0aXZlID8%2FIHJlc3BvbnNlPy5pc1ZhbGlkID8%2FIHRydWUsCiAgICAgICAgcmVtYWluaW5nLAogICAgICAgIHVuaXQKICAgICAgfTsKICAgIH0KICB9KQ%3D%3D&usageAutoInterval=30)
- [导入到 magpie](magpie://import?name=%E6%97%B6%E9%9B%A8API&baseUrl=https%3A%2F%2Fsshzyu.com&homepage=https%3A%2F%2Fsshzyu.com&endpoints=claude%2Ccodex%2Cgemini%2Cchat%2Cembeddings&agents=claude-code)

还没有工具：[下载 CC Switch](https://github.com/farion1231/cc-switch/releases/latest) · [下载 magpie](https://github.com/magpie-ai/magpie/releases/latest)。导入没反应时，确认工具已安装并运行，换 Chrome 或 Edge 再点一次。

### 或手动配置

不用导入工具时，把下面配置写入 `~/.claude/settings.json`，或在终端设置环境变量，效果相同。

**settings.json**

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://sshzyu.com",
    "ANTHROPIC_AUTH_TOKEN": "sk-在这里填你的密钥",
    "ANTHROPIC_MODEL": "claude-sonnet-4-5"
  }
}
```

**Shell**

```bash
export ANTHROPIC_BASE_URL="https://sshzyu.com"
export ANTHROPIC_AUTH_TOKEN="sk-在这里填你的密钥"
export ANTHROPIC_MODEL="claude-sonnet-4-5"
```

**PowerShell**

```powershell
$env:ANTHROPIC_BASE_URL="https://sshzyu.com"
$env:ANTHROPIC_AUTH_TOKEN="sk-在这里填你的密钥"
$env:ANTHROPIC_MODEL="claude-sonnet-4-5"
```

**Claude Desktop**：在客户端的第三方服务商设置里逐项填入：

| 项 | 值 |
| --- | --- |
| 服务商名称 | 时雨API |
| 接口地址 | `https://sshzyu.com` |
| API 密钥 | `sk-在这里填你的密钥` |

- 密钥需绑定含 Claude 模型的分组，模型名以分组可用范围为准。
- 改完新开终端再运行 `claude`，旧终端的环境变量不会自动更新。Desktop 填好后保存并重启客户端。

## 3. 启动

新开终端，在项目目录里运行：

```bash
claude
```
