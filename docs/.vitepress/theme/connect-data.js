// frontend/src/utils/ccswitchImport.ts
var CC_SWITCH_USAGE_SCRIPT = `({
    request: {
      url: "{{baseUrl}}".replace(/\\/+$/, "").replace(/\\/v1$/, "") + "/v1/usage",
      method: "GET",
      headers: { "Authorization": "Bearer {{apiKey}}" }
    },
    extractor: function(response) {
      const remaining = response?.remaining ?? response?.quota?.remaining ?? response?.balance;
      const unit = response?.unit ?? response?.quota?.unit ?? "USD";
      return {
        isValid: response?.is_active ?? response?.isValid ?? true,
        remaining,
        unit
      };
    }
  })`;

// frontend/src/features/connect/agents.ts
var SITE_ORIGIN = "https://sshzyu.com";
var PROVIDER_NAME = "\u65F6\u96E8API";
var KEY_PLACEHOLDER = "sk-\u5728\u8FD9\u91CC\u586B\u4F60\u7684\u5BC6\u94A5";
var OVERVIEW_PAGES = [
  {
    slug: "cc-switch",
    name: "CC Switch",
    tagline: "\u4E00\u4E2A\u5F00\u5173\uFF0C\u5207\u6362\u6240\u6709\u7F16\u7A0B Agent \u7684\u4F9B\u5E94\u5546",
    intro: "\u628A\u65F6\u96E8API \u4F5C\u4E3A\u4F9B\u5E94\u5546\u5BFC\u5165 CC Switch\uFF0CClaude Code\u3001Codex\u3001Gemini CLI \u5171\u7528\u540C\u4E00\u628A\u5BC6\u94A5\uFF0C\u5207\u6362\u4E0D\u7528\u6539\u914D\u7F6E\u6587\u4EF6\u3002",
    homepage: "https://ccswitch.io",
    downloadUrl: "https://github.com/farion1231/cc-switch/releases/latest"
  },
  {
    slug: "magpie",
    name: "magpie",
    tagline: "\u4E00\u6B21\u5BFC\u5165\uFF0C\u5168\u90E8 Agent \u5171\u7528",
    intro: "\u628A\u65F6\u96E8API \u5BFC\u5165 magpie \u540E\uFF0C\u684C\u9762\u7AEF\u5404 Agent \u8D70\u539F\u751F\u63A5\u53E3\u5171\u7528\u6240\u9009\u5BC6\u94A5\uFF0C\u4E0D\u5FC5\u9010\u4E2A\u586B\u5199\u7AEF\u70B9\u548C\u6A21\u578B\u3002",
    homepage: "https://magpie-ai.com",
    downloadUrl: "https://github.com/magpie-ai/magpie/releases/latest"
  }
];
var K = "{{KEY}}";
var AGENT_GUIDES = [
  {
    slug: "claude-code",
    name: "Claude Code",
    tagline: "\u7EC8\u7AEF\u91CC\u7684\u7F16\u7A0B Agent",
    intro: "\u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF0C\u6A21\u578B\u8D70 Anthropic \u539F\u751F\u63A5\u53E3\u3002\u628A\u7AEF\u70B9\u6307\u5411\u65F6\u96E8API \u540E\u5373\u53EF\u4F7F\u7528 Claude \u7CFB\u5217\u6A21\u578B\uFF0C\u6309\u91CF\u8BA1\u8D39\u3002",
    homepage: "https://code.claude.com/docs",
    ccApp: "claude",
    defaultModel: "claude-sonnet-4-5",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "macOS / Linux", code: "curl -fsSL https://claude.ai/install.sh | bash" },
      { label: "Windows PowerShell", code: "irm https://claude.ai/install.ps1 | iex" },
      { label: "Windows CMD", code: "curl -fsSL https://claude.ai/install.cmd -o install.cmd && install.cmd" },
      { label: "Homebrew", code: "brew install --cask claude-code" },
      { label: "npm\uFF08\u5DF2\u5F03\u7528\uFF09", code: "npm install -g @anthropic-ai/claude-code" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C claude --version \u80FD\u770B\u5230\u7248\u672C\u53F7\u5373\u53EF\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u628A\u4E0B\u9762\u914D\u7F6E\u5199\u5165 ~/.claude/settings.json\uFF0C\u6216\u5728\u7EC8\u7AEF\u8BBE\u7F6E\u73AF\u5883\u53D8\u91CF\uFF0C\u6548\u679C\u76F8\u540C\u3002",
    manualTabs: [
      {
        label: "settings.json",
        code: `{
  "env": {
    "ANTHROPIC_BASE_URL": "${SITE_ORIGIN}",
    "ANTHROPIC_AUTH_TOKEN": "${K}",
    "ANTHROPIC_MODEL": "claude-sonnet-4-5"
  }
}`
      },
      {
        label: "Shell",
        code: `export ANTHROPIC_BASE_URL="${SITE_ORIGIN}"
export ANTHROPIC_AUTH_TOKEN="${K}"
export ANTHROPIC_MODEL="claude-sonnet-4-5"`
      },
      {
        label: "PowerShell",
        code: `$env:ANTHROPIC_BASE_URL="${SITE_ORIGIN}"
$env:ANTHROPIC_AUTH_TOKEN="${K}"
$env:ANTHROPIC_MODEL="claude-sonnet-4-5"`
      }
    ],
    manualNotes: [
      "\u5BC6\u94A5\u9700\u7ED1\u5B9A\u542B Claude \u6A21\u578B\u7684\u5206\u7EC4\uFF0C\u6A21\u578B\u540D\u4EE5\u5206\u7EC4\u53EF\u7528\u8303\u56F4\u4E3A\u51C6\u3002",
      "\u6539\u5B8C\u65B0\u5F00\u7EC8\u7AEF\u518D\u8FD0\u884C claude\uFF0C\u65E7\u7EC8\u7AEF\u7684\u73AF\u5883\u53D8\u91CF\u4E0D\u4F1A\u81EA\u52A8\u66F4\u65B0\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF1A",
    launchCode: "claude"
  },
  {
    slug: "claude-desktop",
    name: "Claude Desktop",
    tagline: "\u684C\u9762\u5BA2\u6237\u7AEF",
    intro: "\u684C\u9762\u5BA2\u6237\u7AEF\uFF0C\u5728\u670D\u52A1\u5546\u8BBE\u7F6E\u91CC\u586B\u5165\u65F6\u96E8API \u7684\u7AEF\u70B9\u4E0E\u5BC6\u94A5\u5373\u53EF\uFF0C\u6A21\u578B\u8D70 Anthropic \u539F\u751F\u63A5\u53E3\u3002",
    homepage: "https://claude.com/download",
    ccApp: "claude",
    defaultModel: "claude-sonnet-4-5",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "macOS", downloadUrl: "https://claude.com/download", downloadLabel: "\u4E0B\u8F7D macOS \u7248" },
      { label: "Windows", downloadUrl: "https://claude.com/download", downloadLabel: "\u4E0B\u8F7D Windows \u7248" }
    ],
    installNote: "\u4E0B\u8F7D\u5BF9\u5E94\u7CFB\u7EDF\u7684\u5B89\u88C5\u5305\uFF0C\u88C5\u597D\u540E\u6253\u5F00\u5BA2\u6237\u7AEF\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u5728\u5BA2\u6237\u7AEF\u7684\u7B2C\u4E09\u65B9\u670D\u52A1\u5546\u8BBE\u7F6E\u91CC\u9010\u9879\u586B\u5165\u4E0B\u9762\u4E09\u9879\u3002",
    manualTabs: [],
    manualParams: [
      { label: "\u670D\u52A1\u5546\u540D\u79F0", value: PROVIDER_NAME },
      { label: "\u63A5\u53E3\u5730\u5740", value: SITE_ORIGIN },
      { label: "API \u5BC6\u94A5", value: K }
    ],
    manualNotes: [
      "\u586B\u597D\u540E\u4FDD\u5B58\u5E76\u91CD\u542F\u5BA2\u6237\u7AEF\uFF0C\u6A21\u578B\u5217\u8868\u91CC\u9009\u62E9\u65F6\u96E8API \u5373\u53EF\u5F00\u59CB\u5BF9\u8BDD\u3002",
      "\u5BC6\u94A5\u9700\u7ED1\u5B9A\u542B Claude \u6A21\u578B\u7684\u5206\u7EC4\u3002"
    ],
    launchNote: "\u6253\u5F00 Claude Desktop\uFF0C\u5728\u6A21\u578B\u5217\u8868\u91CC\u9009\u62E9\u65F6\u96E8API \u5373\u53EF\u5F00\u59CB\u5BF9\u8BDD\u3002"
  },
  {
    slug: "codex",
    name: "Codex",
    tagline: "OpenAI \u7F16\u7A0B Agent",
    intro: "OpenAI \u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF0C\u8D70\u539F\u751F Responses \u534F\u8BAE\uFF0C\u65F6\u96E8API \u5DF2\u517C\u5BB9\uFF0C\u914D\u7F6E\u4E00\u6B21\u5373\u53EF\u4F7F\u7528 GPT \u7CFB\u5217\u6A21\u578B\u3002",
    homepage: "https://developers.openai.com/codex",
    ccApp: "codex",
    defaultModel: "gpt-6.3-astra",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "macOS / Linux", code: "curl -fsSL https://chatgpt.com/codex/install.sh | sh" },
      { label: "Windows", code: 'powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"' },
      { label: "npm", code: "npm install -g @openai/codex" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C codex --version \u9A8C\u8BC1\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u628A\u4E0B\u9762\u914D\u7F6E\u5199\u5165 ~/.codex/config.toml\uFF0C\u5E76\u628A\u5BC6\u94A5\u5199\u5165 ~/.codex/auth.json\u3002",
    manualTabs: [
      {
        label: "config.toml",
        code: `model_provider = "shiyu"
model = "gpt-6.3-astra"

[model_providers.shiyu]
name = "${PROVIDER_NAME}"
base_url = "${SITE_ORIGIN}/v1"
wire_api = "responses"
env_key = "SHIYU_API_KEY"`
      },
      {
        label: "auth.json",
        code: `{
  "SHIYU_API_KEY": "${K}"
}`
      }
    ],
    manualNotes: [
      '\u4E5F\u53EF\u4EE5\u6539\u7528\u73AF\u5883\u53D8\u91CF\uFF1Aexport SHIYU_API_KEY="\u4F60\u7684\u5BC6\u94A5"\uFF0C\u4E0E auth.json \u4E8C\u9009\u4E00\u3002',
      "\u5BC6\u94A5\u9700\u7ED1\u5B9A\u542B GPT \u6A21\u578B\u7684\u5206\u7EC4\uFF0C\u6539\u5B8C\u65B0\u5F00\u7EC8\u7AEF\u8FD0\u884C codex\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF1A",
    launchCode: "codex"
  },
  {
    slug: "deepseek-harness",
    name: "DeepSeek Harness",
    tagline: "DeepSeek \u7F16\u7A0B\u5916\u58F3",
    intro: "\u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF08dsh\uFF09\uFF0C\u53EF\u901A\u8FC7 CC Switch \u6216 magpie \u4E00\u952E\u5BFC\u5165\uFF0C\u6216\u6309\u4E0B\u9762\u65B9\u5F0F\u624B\u52A8\u63A5\u5165\u65F6\u96E8API\u3002",
    homepage: "https://github.com/deepseek-ai/deepseek-harness",
    ccApp: "dsh",
    defaultModel: "deepseek-v4.1-flash",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "npm", code: "npm install -g @deepseek-ai/dsh" },
      { label: "pnpm", code: "pnpm add -g @deepseek-ai/dsh" },
      { label: "npx \u76F4\u63A5\u8FD0\u884C", code: "npx @deepseek-ai/dsh" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C dsh --version \u9A8C\u8BC1\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u5728\u7EC8\u7AEF\u8BBE\u7F6E\u4E0B\u9762\u4E09\u4E2A\u73AF\u5883\u53D8\u91CF\u5373\u53EF\u3002",
    manualTabs: [
      {
        label: "Shell",
        code: `export OPENAI_BASE_URL="${SITE_ORIGIN}/v1"
export OPENAI_API_KEY="${K}"
export MODEL="deepseek-v4.1-flash"`
      },
      {
        label: "PowerShell",
        code: `$env:OPENAI_BASE_URL="${SITE_ORIGIN}/v1"
$env:OPENAI_API_KEY="${K}"
$env:MODEL="deepseek-v4.1-flash"`
      }
    ],
    manualNotes: [
      "\u5BC6\u94A5\u9700\u7ED1\u5B9A\u542B\u56FD\u4EA7\u6A21\u578B\u7684\u5206\u7EC4\uFF0C\u6A21\u578B\u540D\u4EE5\u5206\u7EC4\u53EF\u7528\u8303\u56F4\u4E3A\u51C6\u3002",
      "\u60F3\u957F\u671F\u751F\u6548\u5C31\u628A\u8FD9\u4E09\u884C\u5199\u8FDB ~/.zshrc \u6216 ~/.bashrc\uFF0C\u6539\u5B8C\u65B0\u5F00\u7EC8\u7AEF\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF1A",
    launchCode: "dsh"
  },
  {
    slug: "pi",
    name: "pi",
    tagline: "\u6781\u7B80\u7EC8\u7AEF Agent",
    intro: "\u6781\u7B80\u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF0C\u53EF\u901A\u8FC7 CC Switch \u6216 magpie \u4E00\u952E\u5BFC\u5165\uFF0C\u6216\u5728\u6A21\u578B\u914D\u7F6E\u91CC\u52A0\u4E00\u4E2A\u65F6\u96E8API \u670D\u52A1\u5546\u3002",
    homepage: "https://pi.dev",
    ccApp: "pi",
    defaultModel: "claude-sonnet-4-5",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "npm", code: "npm install -g @mariozechner/pi-coding-agent" },
      { label: "pnpm", code: "pnpm add -g @mariozechner/pi-coding-agent" },
      { label: "yarn", code: "yarn global add @mariozechner/pi-coding-agent" },
      { label: "bun", code: "bun add -g @mariozechner/pi-coding-agent" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C pi --version \u9A8C\u8BC1\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u628A\u4E0B\u9762\u914D\u7F6E\u5199\u5165 ~/.pi/agent/models.json\u3002",
    manualTabs: [
      {
        label: "models.json",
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
      "\u4FDD\u5B58\u540E\u8FD0\u884C pi\uFF0C\u7528 /model \u9009\u62E9\u65F6\u96E8API \u7684\u6A21\u578B\u3002",
      "\u6A21\u578B\u5217\u8868\u6309\u5BC6\u94A5\u6240\u7ED1\u5206\u7EC4\u7684\u53EF\u7528\u8303\u56F4\u589E\u51CF\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF0C\u518D\u7528 /model \u9009\u62E9\u65F6\u96E8API \u7684\u6A21\u578B\uFF1A",
    launchCode: "pi"
  },
  {
    slug: "gemini-cli",
    name: "Gemini CLI",
    tagline: "Google \u7EC8\u7AEF Agent",
    intro: "Google \u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF0C\u8D70\u539F\u751F Gemini \u63A5\u53E3\uFF0C\u65F6\u96E8API \u5DF2\u517C\u5BB9\uFF0C\u586B\u7AEF\u70B9\u548C\u5BC6\u94A5\u5373\u53EF\u3002",
    homepage: "https://geminicli.com",
    ccApp: "gemini",
    defaultModel: "gemini-2.5-pro",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "npm", code: "npm install -g @google/gemini-cli" },
      { label: "Homebrew", code: "brew install gemini-cli" },
      { label: "npx \u76F4\u63A5\u8FD0\u884C", code: "npx @google/gemini-cli" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C gemini --version \u9A8C\u8BC1\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u628A\u4E0B\u9762\u914D\u7F6E\u5199\u5165\u9879\u76EE\u6216\u7528\u6237\u76EE\u5F55\u7684 .env\uFF0C\u6216\u5728\u7EC8\u7AEF\u8BBE\u7F6E\u73AF\u5883\u53D8\u91CF\u3002",
    manualTabs: [
      {
        label: ".env",
        code: `GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
GEMINI_API_KEY="${K}"
GEMINI_MODEL="gemini-2.5-pro"`
      },
      {
        label: "Shell",
        code: `export GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
export GEMINI_API_KEY="${K}"
export GEMINI_MODEL="gemini-2.5-pro"`
      },
      {
        label: "PowerShell",
        code: `$env:GOOGLE_GEMINI_BASE_URL="${SITE_ORIGIN}"
$env:GEMINI_API_KEY="${K}"
$env:GEMINI_MODEL="gemini-2.5-pro"`
      }
    ],
    manualNotes: [
      "\u5BC6\u94A5\u9700\u7ED1\u5B9A\u542B Gemini \u6A21\u578B\u7684\u5206\u7EC4\u3002",
      "\u6539\u5B8C\u65B0\u5F00\u7EC8\u7AEF\u518D\u8FD0\u884C gemini\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF1A",
    launchCode: "gemini"
  },
  {
    slug: "opencode",
    name: "OpenCode",
    tagline: "\u5F00\u6E90\u7EC8\u7AEF Agent",
    intro: "\u5F00\u6E90\u7EC8\u7AEF\u7F16\u7A0B\u667A\u80FD\u4F53\uFF0C\u540C\u65F6\u652F\u6301 OpenAI \u4E0E Anthropic \u534F\u8BAE\uFF0C\u5728\u914D\u7F6E\u91CC\u58F0\u660E\u65F6\u96E8API \u670D\u52A1\u5546\u5373\u53EF\u3002",
    homepage: "https://opencode.ai",
    ccApp: "opencode",
    defaultModel: "claude-sonnet-4-5",
    importTools: ["cc-switch", "magpie"],
    install: [
      { label: "\u5B98\u65B9\u811A\u672C", code: "curl -fsSL https://opencode.ai/install | bash" },
      { label: "npm", code: "npm install -g opencode-ai" },
      { label: "Homebrew", code: "brew install anomalyco/tap/opencode" },
      { label: "Scoop", code: "scoop install opencode" }
    ],
    installNote: "\u4EFB\u9009\u4E00\u79CD\u65B9\u5F0F\u5B89\u88C5\uFF0C\u88C5\u5B8C\u8FD0\u884C opencode --version \u9A8C\u8BC1\u3002",
    manualIntro: "\u4E0D\u7528\u5BFC\u5165\u5DE5\u5177\u65F6\uFF0C\u628A\u4E0B\u9762\u914D\u7F6E\u5199\u5165 ~/.config/opencode/opencode.json\uFF0C\u6216\u653E\u5728\u9879\u76EE\u6839\u76EE\u5F55\u3002",
    manualTabs: [
      {
        label: "opencode.json",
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
      "\u4FDD\u5B58\u540E\u8FD0\u884C opencode\uFF0C\u5728\u6A21\u578B\u5217\u8868\u91CC\u9009\u62E9\u65F6\u96E8API\u3002",
      "\u6A21\u578B\u5217\u8868\u6309\u5BC6\u94A5\u6240\u7ED1\u5206\u7EC4\u7684\u53EF\u7528\u8303\u56F4\u589E\u51CF\u3002"
    ],
    launchNote: "\u65B0\u5F00\u7EC8\u7AEF\uFF0C\u5728\u9879\u76EE\u76EE\u5F55\u91CC\u8FD0\u884C\uFF0C\u5728\u6A21\u578B\u5217\u8868\u91CC\u9009\u62E9\u65F6\u96E8API\uFF1A",
    launchCode: "opencode"
  }
];
function fillKey(template, key) {
  return template.split("{{KEY}}").join(key || KEY_PLACEHOLDER);
}
function buildMagpieDeeplink(apiKey, agentSlug) {
  const params = new URLSearchParams({
    name: PROVIDER_NAME,
    baseUrl: SITE_ORIGIN,
    homepage: SITE_ORIGIN,
    endpoints: "claude,codex,gemini,chat,embeddings",
    agents: agentSlug || AGENT_GUIDES.map((a) => a.slug).join(",")
  });
  if (apiKey) params.set("apiKey", apiKey);
  return `magpie://import?${params.toString()}`;
}
var CC_SWITCH_MODELS = {
  claude: "claude-sonnet-4-5",
  codex: "gpt-6.3-astra",
  gemini: "gemini-2.5-pro",
  opencode: "claude-sonnet-4-5",
  pi: "claude-sonnet-4-5",
  dsh: "deepseek-v4.1-flash"
};
var CC_SWITCH_OPENAI_FORMATS = {
  pi: "openai_responses",
  dsh: "openai_chat"
};
function buildCcSwitchDeeplink(app = "claude", apiKey, model) {
  const params = new URLSearchParams({
    resource: "provider",
    app,
    name: PROVIDER_NAME,
    homepage: SITE_ORIGIN,
    endpoint: CC_SWITCH_OPENAI_FORMATS[app] ? `${SITE_ORIGIN}/v1` : SITE_ORIGIN,
    model: model || CC_SWITCH_MODELS[app] || CC_SWITCH_MODELS.claude,
    configFormat: "json",
    usageEnabled: "true",
    usageScript: btoa(CC_SWITCH_USAGE_SCRIPT),
    usageAutoInterval: "30"
  });
  if (CC_SWITCH_OPENAI_FORMATS[app]) params.set("apiFormat", CC_SWITCH_OPENAI_FORMATS[app]);
  if (apiKey) params.set("apiKey", apiKey);
  return `ccswitch://v1/import?${params.toString()}`;
}
export {
  AGENT_GUIDES,
  KEY_PLACEHOLDER,
  OVERVIEW_PAGES,
  PROVIDER_NAME,
  SITE_ORIGIN,
  buildCcSwitchDeeplink,
  buildMagpieDeeplink,
  fillKey
};
