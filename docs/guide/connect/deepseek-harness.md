---
title: DeepSeek Harness
---

# DeepSeek Harness

终端编程智能体（dsh），可通过 CC Switch 或 magpie 一键导入，或按下面方式手动接入时雨API。[前往官网 ↗](https://github.com/deepseek-ai/deepseek-harness)

## 1. 安装

**npm**

```bash
npm install -g @deepseek-ai/dsh
```

**pnpm**

```bash
pnpm add -g @deepseek-ai/dsh
```

**npx 直接运行**

```bash
npx @deepseek-ai/dsh
```

任选一种方式安装，装完运行 `dsh --version` 验证。

## 2. 接入时雨API

打开控制台的 [DeepSeek Harness 接入页](https://sshzyu.com/connect/deepseek-harness)，选择已创建的密钥，用 CC Switch 或 magpie 一键导入。没有密钥先到 [API 密钥](https://sshzyu.com/keys) 创建。

### 或手动配置

不用导入工具时，在终端设置下面三个环境变量即可。

**Shell**

```bash
export OPENAI_BASE_URL="https://sshzyu.com/v1"
export OPENAI_API_KEY="sk-在这里填你的密钥"
export MODEL="deepseek-v4.1-flash"
```

**PowerShell**

```powershell
$env:OPENAI_BASE_URL="https://sshzyu.com/v1"
$env:OPENAI_API_KEY="sk-在这里填你的密钥"
$env:MODEL="deepseek-v4.1-flash"
```

- 密钥需绑定含国产模型的分组，模型名以分组可用范围为准。
- 想长期生效就把这三行写进 `~/.zshrc` 或 `~/.bashrc`，改完新开终端。

## 3. 启动

新开终端，在项目目录里运行：

```bash
dsh
```
