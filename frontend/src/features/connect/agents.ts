import { CC_SWITCH_USAGE_SCRIPT } from '@/utils/ccswitchImport'

// 接入指南（/connect）数据驱动配置：总览页与各 Agent 向导共用同一模板渲染。
export const SITE_ORIGIN = 'https://sshzyu.com'
export const PROVIDER_NAME = '时雨API'
export const KEY_PLACEHOLDER = 'sk-在这里填你的密钥'

export interface InstallMethod {
  label: string
  code?: string
  note?: string
  downloadUrl?: string
  downloadLabel?: string
}

export interface ManualTab {
  label: string
  code: string
}

export interface AgentGuide {
  slug: string
  name: string
  tagline: string
  intro: string
  homepage?: string
  install: InstallMethod[]
  installNote?: string
  /** 可用的导入工具；单工具时不显示切换 tab */
  importTools: Array<'cc-switch' | 'magpie'>
  /** 手动配置子节说明 */
  manualIntro: string
  /** 手动配置代码 tab，{{KEY}} 会被所选密钥替换；desktop 为供应商参数行 */
  manualTabs: ManualTab[]
  manualParams?: Array<{ label: string; value: string }>
  /** 代码下方两条 • 说明 */
  manualNotes: string[]
  launchNote: string
  launchCode?: string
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
    downloadUrl: 'https://github.com/farion1231/cc-switch/releases/latest'
  },
  {
    slug: 'magpie',
    name: 'magpie',
    tagline: '一次导入，全部 Agent 共用',
    intro: '把时雨API 导入 magpie 后，桌面端各 Agent 走原生接口共用所选密钥，不必逐个填写端点和模型。',
    homepage: 'https://magpie-ai.com',
    downloadUrl: 'https://github.com/magpie-ai/magpie/releases/latest'
  }
] as const

export type OverviewSlug = (typeof OVERVIEW_PAGES)[number]['slug']

const K = '{{KEY}}'

export const AGENT_GUIDES: AgentGuide[] = [
  {
    slug: 'claude-code',
    name: 'Claude Code',
    tagline: '终端里的编程 Agent',
    intro: '终端编程智能体，模型走 Anthropic 原生接口。把端点指向时雨API 后即可使用 Claude 系列模型，按量计费。',
    homepage: 'https://code.claude.com/docs',
    ccApp: 'claude',
    defaultModel: 'claude-sonnet-4-5',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'macOS / Linux', code: 'curl -fsSL https://claude.ai/install.sh | bash' },
      { label: 'Windows PowerShell', code: 'irm https://claude.ai/install.ps1 | iex' },
      { label: 'Windows CMD', code: 'curl -fsSL https://claude.ai/install.cmd -o install.cmd && install.cmd' },
      { label: 'Homebrew', code: 'brew install --cask claude-code' },
      { label: 'npm（已弃用）', code: 'npm install -g @anthropic-ai/claude-code' }
    ],
    installNote: '任选一种方式安装，装完运行 claude --version 能看到版本号即可。',
    manualIntro: '不用导入工具时，把下面配置写入 ~/.claude/settings.json，或在终端设置环境变量，效果相同。',
    manualTabs: [
      {
        label: 'settings.json',
        code: `{
  "env": {
    "ANTHROPIC_BASE_URL": "${SITE_ORIGIN}",
    "ANTHROPIC_AUTH_TOKEN": "${K}",
    "ANTHROPIC_MODEL": "claude-sonnet-4-5"
  }
}`
      },
      {
        label: 'Shell',
        code: `export ANTHROPIC_BASE_URL="${SITE_ORIGIN}"
export ANTHROPIC_AUTH_TOKEN="${K}"
export ANTHROPIC_MODEL="claude-sonnet-4-5"`
      },
      {
        label: 'PowerShell',
        code: `$env:ANTHROPIC_BASE_URL="${SITE_ORIGIN}"
$env:ANTHROPIC_AUTH_TOKEN="${K}"
$env:ANTHROPIC_MODEL="claude-sonnet-4-5"`
      }
    ],
    manualNotes: [
      '密钥需绑定含 Claude 模型的分组，模型名以分组可用范围为准。',
      '改完新开终端再运行 claude，旧终端的环境变量不会自动更新。'
    ],
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'claude'
  },
  {
    slug: 'claude-desktop',
    name: 'Claude Desktop',
    tagline: '桌面客户端',
    intro: '桌面客户端，在服务商设置里填入时雨API 的端点与密钥即可，模型走 Anthropic 原生接口。',
    homepage: 'https://claude.com/download',
    ccApp: 'claude',
    defaultModel: 'claude-sonnet-4-5',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'macOS', downloadUrl: 'https://claude.com/download', downloadLabel: '下载 macOS 版' },
      { label: 'Windows', downloadUrl: 'https://claude.com/download', downloadLabel: '下载 Windows 版' }
    ],
    installNote: '下载对应系统的安装包，装好后打开客户端。',
    manualIntro: '不用导入工具时，在客户端的第三方服务商设置里逐项填入下面三项。',
    manualTabs: [],
    manualParams: [
      { label: '服务商名称', value: PROVIDER_NAME },
      { label: '接口地址', value: SITE_ORIGIN },
      { label: 'API 密钥', value: K }
    ],
    manualNotes: [
      '填好后保存并重启客户端，模型列表里选择时雨API 即可开始对话。',
      '密钥需绑定含 Claude 模型的分组。'
    ],
    launchNote: '打开 Claude Desktop，在模型列表里选择时雨API 即可开始对话。'
  },
  {
    slug: 'codex',
    name: 'Codex',
    tagline: 'OpenAI 编程 Agent',
    intro: 'OpenAI 终端编程智能体，走原生 Responses 协议，时雨API 已兼容，配置一次即可使用 GPT 系列模型。',
    homepage: 'https://developers.openai.com/codex',
    ccApp: 'codex',
    defaultModel: 'gpt-6.3-astra',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'macOS / Linux', code: 'curl -fsSL https://chatgpt.com/codex/install.sh | sh' },
      { label: 'Windows', code: 'powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"' },
      { label: 'npm', code: 'npm install -g @openai/codex' }
    ],
    installNote: '任选一种方式安装，装完运行 codex --version 验证。',
    manualIntro: '不用导入工具时，把下面配置写入 ~/.codex/config.toml，并把密钥写入 ~/.codex/auth.json。',
    manualTabs: [
      {
        label: 'config.toml',
        code: `model_provider = "shiyu"
model = "gpt-6.3-astra"

[model_providers.shiyu]
name = "${PROVIDER_NAME}"
base_url = "${SITE_ORIGIN}/v1"
wire_api = "responses"
env_key = "SHIYU_API_KEY"`
      },
      {
        label: 'auth.json',
        code: `{
  "SHIYU_API_KEY": "${K}"
}`
      }
    ],
    manualNotes: [
      '也可以改用环境变量：export SHIYU_API_KEY="你的密钥"，与 auth.json 二选一。',
      '密钥需绑定含 GPT 模型的分组，改完新开终端运行 codex。'
    ],
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'codex'
  },
  {
    slug: 'deepseek-harness',
    name: 'DeepSeek Harness',
    tagline: 'DeepSeek 编程外壳',
    intro: '终端编程智能体（dsh），可通过 CC Switch 或 magpie 一键导入，或按下面方式手动接入时雨API。',
    homepage: 'https://github.com/deepseek-ai/deepseek-harness',
    ccApp: 'dsh',
    defaultModel: 'deepseek-v4.1-flash',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'npm', code: 'npm install -g @deepseek-ai/dsh' },
      { label: 'pnpm', code: 'pnpm add -g @deepseek-ai/dsh' },
      { label: 'npx 直接运行', code: 'npx @deepseek-ai/dsh' }
    ],
    installNote: '任选一种方式安装，装完运行 dsh --version 验证。',
    manualIntro: '不用导入工具时，在终端设置下面三个环境变量即可。',
    manualTabs: [
      {
        label: 'Shell',
        code: `export OPENAI_BASE_URL="${SITE_ORIGIN}/v1"
export OPENAI_API_KEY="${K}"
export MODEL="deepseek-v4.1-flash"`
      },
      {
        label: 'PowerShell',
        code: `$env:OPENAI_BASE_URL="${SITE_ORIGIN}/v1"
$env:OPENAI_API_KEY="${K}"
$env:MODEL="deepseek-v4.1-flash"`
      }
    ],
    manualNotes: [
      '密钥需绑定含国产模型的分组，模型名以分组可用范围为准。',
      '想长期生效就把这三行写进 ~/.zshrc 或 ~/.bashrc，改完新开终端。'
    ],
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'dsh'
  },
  {
    slug: 'pi',
    name: 'pi',
    tagline: '极简终端 Agent',
    intro: '极简终端编程智能体，可通过 CC Switch 或 magpie 一键导入，或在模型配置里加一个时雨API 服务商。',
    homepage: 'https://pi.dev',
    ccApp: 'pi',
    defaultModel: 'claude-sonnet-4-5',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'npm', code: 'npm install -g @mariozechner/pi-coding-agent' },
      { label: 'pnpm', code: 'pnpm add -g @mariozechner/pi-coding-agent' },
      { label: 'yarn', code: 'yarn global add @mariozechner/pi-coding-agent' },
      { label: 'bun', code: 'bun add -g @mariozechner/pi-coding-agent' }
    ],
    installNote: '任选一种方式安装，装完运行 pi --version 验证。',
    manualIntro: '不用导入工具时，把下面配置写入 ~/.pi/agent/models.json。',
    manualTabs: [
      {
        label: 'models.json',
        code: `{
  "providers": {
    "shiyu": {
      "baseUrl": "${SITE_ORIGIN}/v1",
      "apiKey": "${K}",
      "api": "openai-responses",
      "models": [
        { "id": "claude-sonnet-4-5", "contextWindow": 200000, "maxTokens": 64000 },
        { "id": "gpt-6.3-astra", "contextWindow": 400000, "maxTokens": 128000 }
      ]
    }
  }
}`
      }
    ],
    manualNotes: [
      '保存后运行 pi，用 /model 选择时雨API 的模型。',
      '模型列表按密钥所绑分组的可用范围增减。'
    ],
    launchNote: '新开终端，在项目目录里运行，再用 /model 选择时雨API 的模型：',
    launchCode: 'pi'
  },
  {
    slug: 'gemini-cli',
    name: 'Gemini CLI',
    tagline: 'Google 终端 Agent',
    intro: 'Google 终端编程智能体，走原生 Gemini 接口，时雨API 已兼容，填端点和密钥即可。',
    homepage: 'https://geminicli.com',
    ccApp: 'gemini',
    defaultModel: 'gemini-2.5-pro',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: 'npm', code: 'npm install -g @google/gemini-cli' },
      { label: 'Homebrew', code: 'brew install gemini-cli' },
      { label: 'npx 直接运行', code: 'npx @google/gemini-cli' }
    ],
    installNote: '任选一种方式安装，装完运行 gemini --version 验证。',
    manualIntro: '不用导入工具时，把下面配置写入项目或用户目录的 .env，或在终端设置环境变量。',
    manualTabs: [
      {
        label: '.env',
        code: `GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
GEMINI_API_KEY="${K}"
GEMINI_MODEL="gemini-2.5-pro"`
      },
      {
        label: 'Shell',
        code: `export GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
export GEMINI_API_KEY="${K}"
export GEMINI_MODEL="gemini-2.5-pro"`
      },
      {
        label: 'PowerShell',
        code: `$env:GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
$env:GEMINI_API_KEY="${K}"
$env:GEMINI_MODEL="gemini-2.5-pro"`
      }
    ],
    manualNotes: [
      '密钥需绑定含 Gemini 模型的分组。',
      '改完新开终端再运行 gemini。'
    ],
    launchNote: '新开终端，在项目目录里运行：',
    launchCode: 'gemini'
  },
  {
    slug: 'opencode',
    name: 'OpenCode',
    tagline: '开源终端 Agent',
    intro: '开源终端编程智能体，同时支持 OpenAI 与 Anthropic 协议，在配置里声明时雨API 服务商即可。',
    homepage: 'https://opencode.ai',
    ccApp: 'opencode',
    defaultModel: 'claude-sonnet-4-5',
    importTools: ['cc-switch', 'magpie'],
    install: [
      { label: '官方脚本', code: 'curl -fsSL https://opencode.ai/install | bash' },
      { label: 'npm', code: 'npm install -g opencode-ai' },
      { label: 'Homebrew', code: 'brew install anomalyco/tap/opencode' },
      { label: 'Scoop', code: 'scoop install opencode' }
    ],
    installNote: '任选一种方式安装，装完运行 opencode --version 验证。',
    manualIntro: '不用导入工具时，把下面配置写入 ~/.config/opencode/opencode.json，或放在项目根目录。',
    manualTabs: [
      {
        label: 'opencode.json',
        code: `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "shiyu": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "${PROVIDER_NAME}",
      "options": {
        "baseURL": "${SITE_ORIGIN}/v1",
        "apiKey": "${K}"
      },
      "models": {
        "claude-sonnet-4-5": { "name": "Claude Sonnet 4.5" },
        "gpt-6.3-astra": { "name": "GPT 6.3 Astra" }
      }
    }
  }
}`
      }
    ],
    manualNotes: [
      '保存后运行 opencode，在模型列表里选择时雨API。',
      '模型列表按密钥所绑分组的可用范围增减。'
    ],
    launchNote: '新开终端，在项目目录里运行，在模型列表里选择时雨API：',
    launchCode: 'opencode'
  }
]

export function fillKey(template: string, key: string | null): string {
  return template.split('{{KEY}}').join(key || KEY_PLACEHOLDER)
}

/** magpie 深链：带所选密钥一次导入 */
export function buildMagpieDeeplink(apiKey?: string, agentSlug?: string): string {
  const params = new URLSearchParams({
    name: PROVIDER_NAME,
    baseUrl: SITE_ORIGIN,
    homepage: SITE_ORIGIN,
    endpoints: 'claude,codex,gemini,chat,embeddings',
    agents: agentSlug || AGENT_GUIDES.map((a) => a.slug).join(',')
  })
  if (apiKey) params.set('apiKey', apiKey)
  return `magpie://import?${params.toString()}`
}

const CC_SWITCH_MODELS: Record<string, string> = {
  claude: 'claude-sonnet-4-5',
  codex: 'gpt-6.3-astra',
  gemini: 'gemini-2.5-pro',
  opencode: 'claude-sonnet-4-5',
  pi: 'claude-sonnet-4-5',
  dsh: 'deepseek-v4.1-flash'
}

// pi / dsh 走 OpenAI 兼容接口：端点带 /v1 并声明 apiFormat（CC Switch 对这两款要求带 model）
const CC_SWITCH_OPENAI_FORMATS: Record<string, string> = {
  pi: 'openai_responses',
  dsh: 'openai_chat'
}

/** CC Switch 深链：与密钥页已验证的导入格式一致（无 enabled，带 model/configFormat/用量脚本） */
export function buildCcSwitchDeeplink(app = 'claude', apiKey?: string, model?: string): string {
  const params = new URLSearchParams({
    resource: 'provider',
    app,
    name: PROVIDER_NAME,
    homepage: SITE_ORIGIN,
    endpoint: CC_SWITCH_OPENAI_FORMATS[app] ? `${SITE_ORIGIN}/v1` : SITE_ORIGIN,
    model: model || CC_SWITCH_MODELS[app] || CC_SWITCH_MODELS.claude,
    configFormat: 'json',
    usageEnabled: 'true',
    usageScript: btoa(CC_SWITCH_USAGE_SCRIPT),
    usageAutoInterval: '30'
  })
  if (CC_SWITCH_OPENAI_FORMATS[app]) params.set('apiFormat', CC_SWITCH_OPENAI_FORMATS[app])
  if (apiKey) params.set('apiKey', apiKey)
  return `ccswitch://v1/import?${params.toString()}`
}
