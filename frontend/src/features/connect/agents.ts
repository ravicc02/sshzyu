// 接入指南（/connect）数据驱动配置：总览页与各 Agent 向导共用同一模板渲染。
export const SITE_ORIGIN = 'https://sshzyu.com'
export const PROVIDER_NAME = '时雨API'
export const KEY_PLACEHOLDER = 'sk-在这里填你的密钥'

export interface InstallMethod {
  label: string
  code?: string
  downloadUrl?: string
  downloadLabel?: string
}

export interface AgentGuide {
  slug: string
  name: string
  tagline: string
  intro: string
  homepage?: string
  accent: string
  install: InstallMethod[]
  /** 手动配置代码块，{{KEY}} 会被已解锁密钥替换 */
  manualTitle: string
  manualCode: string
  manualNote?: string
  installNote?: string
  launchNote: string
  launchCode: string
  /** CC Switch 导入 app 参数 */
  ccApp?: string
  defaultModel?: string
}

export const OVERVIEW_PAGES = [
  {
    slug: 'cc-switch',
    name: 'CC Switch',
    tagline: '一个开关，切换所有编程 Agent 的供应商',
    intro: '把时雨API 作为供应商导入 CC Switch，Claude Code、Codex、Gemini CLI 共用同一把密钥，切换不用改配置文件。',
    homepage: 'https://ccswitch.io',
    downloadUrl: 'https://github.com/farion1231/cc-switch/releases/latest',
    accent: '#2563eb'
  },
  {
    slug: 'magpie',
    name: 'magpie',
    tagline: '一次导入，全部 Agent 共用',
    intro: '把时雨API 导入 magpie 后，桌面端各 Agent 走原生接口共用所选密钥，不必逐个填写端点和模型。',
    homepage: 'https://magpie-ai.com',
    downloadUrl: 'https://github.com/magpie-ai/magpie/releases/latest',
    accent: '#7c3aed'
  }
] as const

export type OverviewSlug = (typeof OVERVIEW_PAGES)[number]['slug']

const claudeEnv = (key: string) => `export ANTHROPIC_BASE_URL="${SITE_ORIGIN}"
export ANTHROPIC_AUTH_TOKEN="${key}"
export ANTHROPIC_MODEL="claude-sonnet-4-5"`

export const AGENT_GUIDES: AgentGuide[] = [
  {
    slug: 'claude-code',
    name: 'Claude Code',
    tagline: '终端里的编程 Agent',
    intro: '装好 Claude Code 后，把端点指向时雨API 即可使用 Claude 系列模型，按量计费。',
    homepage: 'https://www.anthropic.com/claude-code',
    accent: '#d97757',
    ccApp: 'claude',
    defaultModel: 'claude-sonnet-4-5',
    install: [
      { label: '官方脚本', code: 'curl -fsSL https://claude.ai/install.sh | bash' },
      { label: 'npm', code: 'npm install -g @anthropic-ai/claude-code' },
      { label: 'Homebrew', code: 'brew install --cask claude-code' }
    ],
    installNote: '任选一种方式安装，装完运行 claude --version 能看到版本号即可。',
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'claude',
    manualTitle: '环境变量（写入 ~/.zshrc 或 ~/.bashrc）',
    manualCode: claudeEnv('{{KEY}}'),
    manualNote: '也可以写进 ~/.claude/settings.json 的 env 字段，效果相同。改完新开终端运行 claude。'
  },
  {
    slug: 'claude-desktop',
    name: 'Claude Desktop',
    tagline: '桌面客户端',
    intro: '下载桌面版后，在服务商设置里填入时雨API 的端点与密钥即可。',
    homepage: 'https://claude.ai/download',
    accent: '#d97757',
    ccApp: 'claude',
    defaultModel: 'claude-sonnet-4-5',
    install: [
      { label: '下载', downloadUrl: 'https://claude.ai/download', downloadLabel: '前往官网下载 Claude Desktop' }
    ],
    installNote: '下载对应系统的安装包，装好后打开客户端。',
    launchNote: '打开 Claude Desktop，在模型列表里选择时雨API 即可开始对话。',
    launchCode: 'open -a Claude',
    manualTitle: '服务商参数（在客户端设置里逐项填写）',
    manualCode: `服务商名称    ${PROVIDER_NAME}
接口地址      ${SITE_ORIGIN}
API 密钥      {{KEY}}
默认模型      claude-sonnet-4-5`,
    manualNote: '填好后保存并重启客户端，模型列表里选择时雨API 即可开始对话。'
  },
  {
    slug: 'codex',
    name: 'Codex',
    tagline: 'OpenAI 编程 Agent',
    intro: 'Codex 走 Responses 接口，时雨API 已兼容，配置一次即可使用 GPT 系列模型。',
    homepage: 'https://openai.com/codex',
    accent: '#10a37f',
    ccApp: 'codex',
    defaultModel: 'gpt-6.1-sol',
    install: [
      { label: 'npm', code: 'npm install -g @openai/codex' },
      { label: 'Homebrew', code: 'brew install --cask codex' }
    ],
    installNote: '任选一种方式安装，装完运行 codex --version 验证。',
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'codex',
    manualTitle: '~/.codex/config.toml',
    manualCode: `model_provider = "shiyu"
model = "gpt-6.1-sol"

[model_providers.shiyu]
name = "${PROVIDER_NAME}"
base_url = "${SITE_ORIGIN}/v1"
wire_api = "responses"
env_key = "SHIYU_API_KEY"`,
    manualNote: '再执行 export SHIYU_API_KEY="{{KEY}}" 写入 shell 配置，新开终端运行 codex。'
  },
  {
    slug: 'deepseek-harness',
    name: 'DeepSeek Harness',
    tagline: 'DeepSeek 编程外壳',
    intro: '把接口地址换成时雨API，国产模型分组即可直接调用。',
    homepage: 'https://github.com/deepseek-ai/deepseek-harness',
    accent: '#4d6bfe',
    defaultModel: 'deepseek-chat',
    install: [
      { label: 'npm', code: 'npm install -g @deepseek-ai/dsh' },
      { label: 'pnpm', code: 'pnpm add -g @deepseek-ai/dsh' },
      { label: 'npx 直接运行', code: 'npx @deepseek-ai/dsh' }
    ],
    installNote: '任选一种方式安装，装完运行 dsh --version 验证。',
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'dsh',
    manualTitle: '环境变量',
    manualCode: `export OPENAI_BASE_URL="${SITE_ORIGIN}/v1"
export OPENAI_API_KEY="{{KEY}}"
export OPENAI_MODEL="deepseek-chat"`,
    manualNote: '密钥需绑定含国产模型的分组；改完新开终端运行。'
  },
  {
    slug: 'pi',
    name: 'pi',
    tagline: '极简终端 Agent',
    intro: '在 pi 的模型配置里加一个时雨API 服务商即可。',
    homepage: 'https://pi.dev',
    accent: '#111827',
    defaultModel: 'claude-sonnet-4-5',
    install: [
      { label: 'npm', code: 'npm install -g @mariozechner/pi-coding-agent' },
      { label: 'pnpm', code: 'pnpm add -g @mariozechner/pi-coding-agent' },
      { label: 'yarn', code: 'yarn global add @mariozechner/pi-coding-agent' },
      { label: 'bun', code: 'bun add -g @mariozechner/pi-coding-agent' }
    ],
    installNote: '任选一种方式安装，装完运行 pi --version 验证。',
    launchNote: '新开终端，在项目目录里运行，再用 /model 选择时雨API 的模型：',
    launchCode: 'pi',
    manualTitle: '~/.pi/agent/models.json',
    manualCode: `{
  "providers": {
    "shiyu": {
      "baseUrl": "${SITE_ORIGIN}/v1",
      "apiKey": "{{KEY}}",
      "api": "anthropic-messages",
      "models": [{ "id": "claude-sonnet-4-5" }, { "id": "gpt-6.1-sol" }]
    }
  }
}`,
    manualNote: '保存后运行 pi，用 /model 选择时雨API 的模型。'
  },
  {
    slug: 'gemini-cli',
    name: 'Gemini CLI',
    tagline: 'Google 终端 Agent',
    intro: 'Gemini CLI 走原生协议，时雨API 已兼容，填端点和密钥即可。',
    homepage: 'https://github.com/google-gemini/gemini-cli',
    accent: '#4285f4',
    ccApp: 'gemini',
    defaultModel: 'gemini-2.5-pro',
    install: [
      { label: 'npm', code: 'npm install -g @google/gemini-cli' },
      { label: 'npx 直接运行', code: 'npx @google/gemini-cli' }
    ],
    installNote: '任选一种方式安装，装完运行 gemini --version 验证。',
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'gemini',
    manualTitle: '环境变量',
    manualCode: `export GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
export GEMINI_API_KEY="{{KEY}}"
export GEMINI_MODEL="gemini-2.5-pro"`,
    manualNote: '改完新开终端运行 gemini。'
  },
  {
    slug: 'opencode',
    name: 'OpenCode',
    tagline: '开源终端 Agent',
    intro: '在 opencode.json 里声明时雨API 服务商，模型随分组可用范围增减。',
    homepage: 'https://opencode.ai',
    accent: '#f59e0b',
    defaultModel: 'claude-sonnet-4-5',
    install: [
      { label: '官方脚本', code: 'curl -fsSL https://opencode.ai/install | bash' },
      { label: 'npm', code: 'npm install -g opencode-ai' }
    ],
    installNote: '任选一种方式安装，装完运行 opencode --version 验证。',
    launchNote: '新开终端，在项目目录里运行，在模型列表里选择时雨API：',
    launchCode: 'opencode',
    manualTitle: '~/.config/opencode/opencode.json',
    manualCode: `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "shiyu": {
      "npm": "@ai-sdk/anthropic",
      "name": "${PROVIDER_NAME}",
      "options": {
        "baseURL": "${SITE_ORIGIN}/v1",
        "apiKey": "{{KEY}}"
      },
      "models": {
        "claude-sonnet-4-5": { "name": "Claude Sonnet 4.5" },
        "gpt-6.1-sol": { "name": "GPT 6.1 Sol" }
      }
    }
  }
}`,
    manualNote: '保存后运行 opencode，在模型列表里选择时雨API。'
  }
]

export function fillKey(template: string, key: string | null): string {
  return template.split('{{KEY}}').join(key || KEY_PLACEHOLDER)
}

/** magpie 深链：先导入服务商（不含密钥），或带密钥一次导入 */
export function buildMagpieDeeplink(apiKey?: string): string {
  const params = new URLSearchParams({
    name: PROVIDER_NAME,
    baseUrl: SITE_ORIGIN,
    homepage: SITE_ORIGIN,
    endpoints: 'claude,codex,gemini,chat,embeddings',
    agents: AGENT_GUIDES.map((a) => a.slug).join(',')
  })
  if (apiKey) params.set('apiKey', apiKey)
  return `magpie://import?${params.toString()}`
}

/** CC Switch 深链：先导入服务商（不含密钥），或带密钥一次导入 */
export function buildCcSwitchDeeplink(app = 'claude', apiKey?: string): string {
  const params = new URLSearchParams({
    resource: 'provider',
    app,
    name: PROVIDER_NAME,
    homepage: SITE_ORIGIN,
    endpoint: SITE_ORIGIN,
    enabled: 'true'
  })
  if (apiKey) params.set('apiKey', apiKey)
  return `ccswitch://v1/import?${params.toString()}`
}
