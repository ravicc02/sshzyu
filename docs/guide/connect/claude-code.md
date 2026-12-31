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

打开控制台的 [Claude Code / Desktop 接入页](https://sshzyu.com/connect/claude-code)，选择已创建的密钥，用 CC Switch 或 magpie 一键导入。没有密钥先到 [API 密钥](https://sshzyu.com/keys) 创建。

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
