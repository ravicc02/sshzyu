<template>
  <!-- Administrator-provided content takes precedence over both built-in home modes. -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe v-if="isHomeContentUrl" :src="homeContent.trim()" :title="siteName" class="h-screen w-full border-0" allowfullscreen></iframe>
    <!-- SECURITY: homeContent is an administrator-only setting. -->
    <div v-else v-html="homeContent"></div>
  </div>

  <div v-else id="home-top" :data-testid="compactHomeEnabled ? 'compact-home' : undefined" class="brand-home" :class="{ 'compact-home': compactHomeEnabled, 'motion-paused': motionPaused }">

    <header class="home-header" :class="{ floating: scrolled }">
      <nav class="home-nav" :aria-label="copy.navigation">
        <button v-if="!compactHomeEnabled" type="button" class="home-icon-link mobile-menu" :aria-label="copy.navigation" aria-haspopup="dialog" @click="menu?.showModal()"><Icon name="menu" /></button>
        <a class="home-brand" href="#home-top">
          <span class="home-brand-symbol"><img :src="siteLogo || BRAND_LOGO" alt="" class="home-brand-mark" /></span>{{ siteName }}
        </a>
        <div v-if="!compactHomeEnabled" class="nav-links">
          <a v-for="link in sections" :key="link.title" :href="link.href">{{ link.title }}</a>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ copy.pricingMore }}</router-link>
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
        </div>
        <div class="home-nav-actions">
          <LocaleSwitcher />
          <button type="button" class="home-icon-link" :aria-label="themeLabel" :title="themeLabel" @click="toggleTheme">
            <Icon :name="isDark ? 'sun' : 'moon'" size="md" />
          </button>
          <button v-if="!compactHomeEnabled" type="button" class="home-icon-link home-motion-toggle" :title="motionLabel" :aria-label="motionLabel" :aria-pressed="motionPaused" @click="motionPaused = !motionPaused">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path v-if="motionPaused" d="m9 5 11 7-11 7Z" /><path v-else d="M8 5v14M16 5v14" /></svg>
          </button>
          <router-link v-if="!compactHomeEnabled && canRegister" class="sign-in" to="/login">{{ t('home.login') }}</router-link>
          <router-link :to="compactHomeEnabled ? consolePath : startPath" class="home-nav-console">
            <span v-if="userInitial" class="home-user-initial">{{ userInitial }}</span>
            {{ isAuthenticated ? t('home.dashboard') : compactHomeEnabled || !canRegister ? t('home.login') : tr('开始使用', 'Get started') }}
          </router-link>
          <router-link v-if="compactHomeEnabled && showModelPlazaEntry" to="/model-plaza" :aria-label="copy.pricingMore" class="home-icon-link"><Icon name="grid" /></router-link>
        </div>
      </nav>
      <dialog ref="menu" class="home-drawer" :aria-label="copy.navigation" @click.self="menu?.close()">
        <div>
          <div class="drawer-head">{{ siteName }}<button type="button" class="home-icon-link" :aria-label="tr('关闭菜单', 'Close menu')" @click="menu?.close()"><Icon name="x" /></button></div>
          <nav @click="menu?.close()">
            <a v-for="link in sections" :key="link.title" :href="link.href">{{ link.title }}</a>
            <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ copy.pricingMore }}</router-link>
            <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
            <router-link :to="consolePath">{{ isAuthenticated ? t('home.dashboard') : t('home.login') }}</router-link>
            <router-link v-if="canRegister" to="/register">{{ copy.footerRegister }}</router-link>
          </nav>
        </div>
      </dialog>
    </header>

    <main v-if="compactHomeEnabled" class="compact-main">
      <div class="compact-content">
        <img :src="siteLogo || BRAND_LOGO" alt="" class="compact-mark" />
        <h1>{{ siteName }}</h1><p>{{ siteSubtitle }}</p>
        <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="home-primary-action">{{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}<Icon name="arrowRight" size="md" /></router-link>
      </div>
    </main>
    <main v-else>
      <section class="home-hero sky" aria-labelledby="home-title">
        <div class="wrap hero-intro">
          <div class="hero-emblem" aria-hidden="true">
            <svg v-if="!siteLogo" viewBox="0 0 380 264" fill="none">
              <circle class="emblem-orbit" cx="190" cy="132" r="118" />
              <path class="emblem-orbit" d="M310 55a143 143 0 0 1 0 154M70 209a143 143 0 0 1 0-154" />
              <g class="emblem-satellite"><path class="emblem-orbit-trail" d="M190 14a118 118 0 0 1 59 15.8" /><circle cx="249" cy="29.8" r="3.5" /></g>
              <path class="emblem-secondary" d="M240 71h-71a40 40 0 0 0 0 80h37a19 19 0 0 1 0 38h-69" />
              <path class="emblem-primary" d="M137 189h69a40 40 0 0 0 0-80h-37a19 19 0 0 1 0-38h71" />
              <circle class="emblem-node" cx="246" cy="71" r="5.5" />
              <circle class="emblem-node-ring" cx="246" cy="71" r="10" />
              <path class="emblem-tick" d="M190 7v8M190 249v8M65 132h8M307 132h8" />
            </svg>
            <img v-else :src="siteLogo" alt="" class="hero-custom-logo" />
          </div>
          <p class="hero-welcome">{{ copy.welcome }}</p>
          <h1 id="home-title"><span>{{ siteName }}</span> <span>{{ siteSubtitle }}</span></h1>
          <p class="hero-description">{{ copy.description }}</p>
          <div class="hero-actions">
            <router-link :to="startPath" class="hero-btn primary">{{ startLabel }}</router-link>
            <a class="hero-btn secondary" href="#pricing">{{ tr('查看模型', 'See models') }}<span><Icon name="arrowRight" size="sm" /></span></a>
          </div>
          <div id="code" ref="sampleFrame" class="sample-frame">
            <div class="sample-card">
              <div class="sample-bar">
                <div role="tablist" :aria-label="tr('接入示例', 'API examples')" @keydown="moveTab">
                  <button v-for="(name, i) in protocols" :id="'protocol-' + i" :key="name" type="button" role="tab" :aria-selected="protocol === i" aria-controls="sample-panel" :tabindex="protocol === i ? 0 : -1" @click="protocol = i">{{ name }}</button>
                </div>
                <button type="button" class="copy-snippet" :aria-label="copyLabel" :title="copyLabel" @click="copyExample">
                  <Icon :name="copied === 'ok' ? 'check' : 'copy'" size="sm" /><span aria-live="polite">{{ copyLabel }}</span>
                </button>
              </div>
              <pre id="sample-panel" ref="samplePanel" role="tabpanel" tabindex="0" :aria-labelledby="'protocol-' + protocol"><code><span v-for="(line, index) in codeLines" :key="index" class="sample-line" :class="{ highlighted: line.highlight }"><span v-for="(token, n) in line.parts" :key="n" :class="token.kind">{{ token.value }}</span>{{ index < codeLines.length - 1 ? '\n' : '' }}</span></code></pre>
            </div>
          </div>
          <p class="sample-note">
            {{ copied === 'manual' ? tr('代码已选中，请手动复制。', 'Code selected. Copy it manually.') : tr('请使用对应分组的密钥', 'Use a key from the matching group') }}
            <a v-if="exampleGroup" href="#pricing" @click="selectedGroupId = exampleGroup.id">{{ exampleGroup.name }} <span aria-hidden="true">↘</span></a>
          </p>
        </div>
      </section>

      <section class="wrap block bento-features">
        <h2>{{ tr('今天用这个，', 'One model today, ') }}<span>{{ tr('明天换那个。', 'another tomorrow.') }}</span></h2>
        <p class="lead">{{ tr('同一分组里，改个模型名就能切换。', 'Switch within a group by changing the model name.') }}</p>
        <div class="bento-grid tool-marquee" @pointermove="bentoLight">
          <article>
            <h3>{{ tr('一个入口，多种模型', 'One endpoint, many models') }}</h3>
            <p>{{ tr('从分组列表里，挑一个适合手头任务的模型。', 'Pick a model for your task from the group list.') }}</p>
            <div v-if="bentoTracks.length" class="bento-strips" aria-hidden="true">
              <div v-for="(track, i) in bentoTracks" :key="i">
                <span v-for="(model, j) in track" :key="j"><BrandIcon :brand="model.platform" :size="17" />{{ model.name }}</span>
              </div>
            </div>
            <a v-else href="#pricing" class="bento-fallback">{{ tr('查看分组', 'View groups') }} ↓</a>
          </article>
          <article>
            <h3>{{ tr('换个地址和密钥', 'Change the URL and key') }}</h3>
            <p>{{ tr('继续用你熟悉的 OpenAI SDK。', 'Keep using your existing OpenAI SDK.') }}</p>
            <div class="bento-wire">
              <svg viewBox="0 0 540 150" preserveAspectRatio="none" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                <path v-for="i in 2" :key="i" d="M0 25H60Q72 25 72 37V63Q72 75 84 75H456Q468 75 468 87V113Q468 125 480 125H540" />
              </svg>
              <code><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M9 7H7a5 5 0 0 0 0 10h2m6 0h2a5 5 0 0 0 0-10h-2M8 12h8" /></svg>{{ apiRoot.replace(/^https?:\/\//, '') }}/v1</code>
            </div>
          </article>
          <article>
            <h3>{{ tr('用一条命令试试', 'Try a single command') }}</h3>
            <p>{{ tr('把对应分组的密钥存入环境变量。', 'Set the group key in your environment.') }}</p>
            <pre class="bento-command"><code>curl <span>{{ apiRoot }}/v1/chat/completions</span> \
  -H "Authorization: Bearer $SSHZYU_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": <span>"{{ examples[0] || 'MODEL_ID' }}"</span>,
    "messages": [{"role": "user",
      "content": "Hello"}]
  }'</code></pre>
          </article>
          <article>
            <h3>{{ tr('不用每家都注册', 'One account') }}</h3>
            <p>{{ tr('一个账户，按分组创建密钥。', 'Create keys for each group in one place.') }}</p>
            <div class="bento-wallet" aria-hidden="true">
              <div class="bento-slip" v-for="(name, i) in ['OpenAI', 'Anthropic', 'Gemini', 'DeepSeek']" :key="name" :style="{ animationDelay: (i * 2.55 - 10.2) + 's' }"><BrandIcon :brand="name" :size="17" />{{ name }}</div>
              <div class="bento-credit"><strong>{{ siteName }}</strong><i></i><code>sk- •••• ••••</code><div><span v-for="name in ['OpenAI', 'Anthropic', 'Gemini', 'DeepSeek']" :key="name"><BrandIcon :brand="name" :size="14" /></span></div></div>
            </div>
          </article>
          <article>
            <h3>{{ tr('今天写点什么？', 'What will you build?') }}</h3>
            <p>{{ tr('从手头的任务开始。', 'Start with a small task.') }}</p>
            <div class="bento-tags"><span v-for="tag in tr('代码审查,写脚本,找 Bug,单元测试,补注释,重构,写文档,查日志,优化 SQL', 'Code review,Scripts,Debug,Unit tests,Comments,Refactor,Docs,Logs,SQL').split(',')" :key="tag">{{ tag }}</span></div>
          </article>
        </div>
      </section>

      <section v-if="orbitPlatforms.length" id="models" class="model-orbit" aria-labelledby="orbit-title">
        <div class="wrap orbit-intro">
          <div>
            <h2 id="orbit-title">{{ tr('各家模型，', 'Many models, ') }}<span>{{ tr('都围着你转。', 'one workspace.') }}</span></h2>
            <p class="lead">{{ tr('写代码、读文档、生成图片，按任务选模型。点一下图标，看看每家有哪些模型可用。', 'Pick a model for coding, reading docs or creating images. Select an icon to preview available models.') }}</p>
          </div>
        </div>
        <div ref="orbitStage" class="orbit-stage" @pointerdown="startOrbitDrag" @pointermove="moveOrbitDrag"
          @pointerup="stopOrbitDrag" @pointercancel="stopOrbitDrag" @lostpointercapture.self="stopOrbitDrag"
          @click.self="orbitActive = ''" @keydown.esc="orbitActive = ''">
          <div class="orbit-plane">
            <canvas ref="orbitDust" width="1200" height="1200" aria-hidden="true"></canvas>
            <i v-for="radius in orbitRadii" :key="radius" :style="{ width: radius + '%', height: radius + '%' }" aria-hidden="true"></i>
            <svg class="orbit-symbol" viewBox="0 0 148 148" fill="none" stroke="currentColor" stroke-linecap="round" aria-hidden="true">
              <path d="M124 13H53a40 40 0 0 0 0 80h37a19 19 0 0 1 0 38H21" stroke-width="3" opacity=".35" />
              <path d="M21 131h69a40 40 0 0 0 0-80H53a19 19 0 0 1 0-38h71" stroke-width="10" />
              <circle cx="130" cy="13" r="9" fill="currentColor" />
            </svg>
            <button v-for="vendor in orbitPlatforms" :key="vendor.brand" class="orbit-node" type="button"
              :aria-expanded="orbitActive === vendor.brand" @pointerenter="hoverOrbitNode($event, vendor.brand)"
              @pointerleave="hoverOrbitNode($event, '')"
              @click="openOrbitNode($event, vendor.brand)" @blur="orbitActive = ''">
              <BrandIcon :brand="vendor.brand" :size="23" />
              <span class="orbit-name">{{ platformLabel(vendor.brand) }}</span>
              <span v-show="orbitActive === vendor.brand" class="orbit-info">
                <span v-for="name in vendor.names" :key="name">{{ name }}</span>
              </span>
            </button>
          </div>
        </div>
      </section>

      <section id="examples" class="scene terminal">
        <div class="wrap split">
          <div>
            <h2>{{ tr('各家模型，', 'Pick a model. ') }}<span>{{ tr('各有拿手好戏。', 'Put it to work.') }}</span></h2>
            <p class="lead">{{ tr('读日志、改接口、补测试。选一个模型，看看它所在的分组和倍率。', 'Read logs, revise APIs or write tests. Pick a model to find its group and rate.') }}</p>
            <div class="model-picks">
              <a v-for="vendor in featuredVendors" :key="vendor.brand" href="#pricing" @click="selectedGroupId = vendor.groupId">
                <BrandIcon :brand="vendor.brand" :size="18" />{{ vendor.name }}<span aria-hidden="true">↘</span>
              </a>
            </div>
          </div>
          <article class="conversation">
            <div class="conversation-bar"><code>server.log</code>{{ tr('示例', 'Example') }}</div>
            <div class="messages">
              <p class="prompt">{{ tr('订单页变慢了，从这几行日志能看出原因吗？', 'Why is the orders page getting slower?') }}</p>
              <p>{{ tr('查订单只用了 12 毫秒。慢在后面，每笔订单都单独查了一次用户表。', 'Fetching orders took just 12 ms. Each order then triggered a separate user lookup.') }}<i class="caret"></i></p>
              <pre>GET /orders            842 ms
  SELECT … FROM orders     12 ms
  SELECT … FROM users       8 ms
    WHERE id = ?          × 100

<span># {{ tr('一次取回这一页的用户', 'Fetch all users for the page') }}</span>
user_ids = {o.user_id for o in orders}
users = User.objects.in_bulk(user_ids)

for order in orders:
    order.user = users.get(order.user_id)</pre>
            </div>
          </article>
        </div>
      </section>

      <section class="scene stage">
        <div class="wrap">
          <h2>{{ tr('同一道题，', 'One problem. ') }}<span>{{ tr('换种写法。', 'Another approach.') }}</span></h2>
          <p class="lead">{{ tr('把输入、输出和限制说清楚，再比较两种实现。', 'Spell out your inputs, outputs and constraints, then compare two solutions.') }}</p>
          <div class="dialogue">
            <div>
              <p class="question">{{ tr('把 [3, 1, 3, 2] 去重，保留原顺序。能用 Python 写个函数吗？', 'Remove duplicates from [3, 1, 3, 2] in Python. Keep the original order.') }}</p>
              <article class="conversation messages">
                <small>{{ tr('写法一 · 示例', 'Example A') }}</small>
                <p>{{ tr('用字典的键去重，第一次出现的位置会保留下来。', 'Dictionary keys keep their insertion order.') }}</p>
                <code>list(dict.fromkeys(items))</code>
              </article>
            </div>
            <article class="conversation messages solution">
              <small>{{ tr('写法二 · 示例', 'Example B') }}</small>
              <p>{{ tr('如果数据来自文件，可以一边读一边返回新值。', 'For a large file, yield each new value as it arrives.') }}<i class="caret"></i></p>
              <pre><span>def</span> unique(items):
    seen = set()
    <span>for</span> item in items:
        <span>if</span> item not in seen:
            seen.add(item)
            <span>yield</span> item

list(unique([3, 1, 3, 2]))  # [3, 1, 2]</pre>
              <p>{{ tr('两种写法都要求元素可哈希。', 'Both versions require hashable values.') }}</p>
            </article>
          </div>
        </div>
      </section>

      <section class="wrap block">
        <h2>{{ tr('用起来省事，', 'Easy to use. ') }}<span>{{ tr('管起来不含糊。', 'Easy to manage.') }}</span></h2>
        <div class="bento-grid bento-admin" @pointermove="bentoLight">
          <article>
            <div class="bento-chart" aria-hidden="true"><strong>12.4k</strong> {{ tr('今天', 'Today') }}
              <svg viewBox="0 0 224 86" preserveAspectRatio="none" fill="none">
                <path fill="currentColor" opacity=".1" d="M0 77Q14 70 28 73T48 69T77 65T97 57T120 53T145 47T171 42T200 25T224 3V86H0Z" />
                <path stroke="currentColor" stroke-width="1.5" pathLength="1" d="M0 77Q14 70 28 73T48 69T77 65T97 57T120 53T145 47T171 42T200 25T224 3" />
              </svg>
            </div>
            <h3>{{ tr('Token 用在哪了', 'Track tokens') }}</h3><p>{{ tr('按模型查看用量', 'Break down usage by model') }}</p>
          </article>
          <article>
            <div class="bento-chart" aria-hidden="true"><strong>US$4.82</strong> {{ tr('本周', 'This week') }}
              <div><i v-for="(n, i) in [43, 60, 51, 74, 66, 94, 84]" :key="i" :style="{ height: n + '%', animationDelay: i * 90 + 'ms' }"></i></div>
            </div>
            <h3>{{ tr('这周花了多少', 'Review spending') }}</h3><p>{{ tr('导出用量明细', 'Export usage records') }}</p>
          </article>
          <article class="bento-large">
            <div class="bento-art" aria-hidden="true">
              <div class="bento-editor"><strong>src / utils / format.ts</strong>
                <i v-for="(n, i) in [92, 78, 86, 44, 88, 70, 82]" :key="i" :style="{ width: n + '%' }"></i>
                <span>{{ tr('模型 A', 'Model A') }}</span><span>{{ tr('模型 B', 'Model B') }}</span>
              </div>
            </div>
            <h3>{{ tr('同一段代码，换个思路', 'Get another take on your code') }}</h3><p>{{ tr('在同一分组里切换模型，对比不同的重构方案。', 'Compare refactoring suggestions from different models in the same group.') }}</p>
          </article>
          <article class="bento-large">
            <div class="bento-art" aria-hidden="true">
              <div class="bento-call"><strong>{{ tr('新请求', 'New request') }}</strong><code>POST /v1/chat/completions</code></div>
              <div class="bento-sequence"><div v-for="(step, i) in tr('验证密钥,选择线路,生成回答,记录用量', 'Validate key,Select route,Generate reply,Record usage').split(',')" :key="i" :style="{ animationDelay: i * .52 + 's' }">{{ step }}<code>{{ ['4ms','2ms','3.1s','6ms'][i] }}</code></div></div>
            </div>
            <h3>{{ tr('每次请求，心里有数', 'See each request') }}</h3><p>{{ tr('在用量明细里核对模型、耗时和费用。', 'Check the model, duration and cost in your usage records.') }}</p>
          </article>
          <article>
            <div class="bento-hub" aria-hidden="true"><span v-for="name in ['OpenAI', 'Anthropic', 'Gemini', 'DeepSeek']" :key="name"><BrandIcon :brand="name" :size="16" /></span><b>S</b></div>
            <h3>{{ tr('按项目分开用', 'Separate projects') }}</h3><p>{{ tr('每个项目一把密钥', 'One key per project') }}</p>
          </article>
          <article>
            <div class="bento-art" aria-hidden="true"><div class="bento-setting">{{ tr('额度上限', 'Quota') }}</div><div class="bento-setting">{{ tr('速率限制', 'Rate limit') }}</div></div>
            <h3>{{ tr('给密钥设限', 'Set key limits') }}</h3><p>{{ tr('控制额度和调用频率', 'Cap spending and requests') }}</p>
          </article>
        </div>
        <p class="bento-note">{{ tr('卡片中的数字和请求过程为示例。', 'Figures and request flow are illustrative.') }}</p>
      </section>

      <section id="pricing" class="wrap block home-pricing" aria-labelledby="pricing-title">
        <h2 id="pricing-title">{{ tr('选好分组，', 'Choose a group. ') }}<span>{{ tr('看实时倍率。', 'See live rates.') }}</span></h2>
        <p class="lead">{{ tr('点击分组，查看这把密钥能用的模型。实际费用还取决于模型单价和用量。', 'Select a group to see its models. Charges also depend on the model price and usage.') }}</p>
        <div class="rate-table" :aria-busy="loadingRates">
          <div class="rate-caption">
            {{ copy.pricingTitle }}
            <button type="button" :disabled="loadingRates" @click="loadPlaza"><Icon name="refresh" size="sm" />{{ loadingRates ? tr('加载中', 'Loading') : tr('刷新', 'Refresh') }}</button>
          </div>
          <p v-if="ratesFailed" role="alert">{{ plazaGroups.length ? tr('刷新失败，当前显示上一次的数据。', 'Refresh failed. Showing previous data.') : tr('暂时无法获取分组，请点击刷新重试。', 'Unable to load groups. Please retry.') }}</p>
          <p v-else-if="!loadingRates && !plazaGroups.length">{{ tr('暂无可展示的分组。', 'No public groups available.') }}</p>
          <table v-if="plazaGroups.length">
            <thead><tr><th scope="col">{{ copy.groupColumn }}</th><th scope="col">{{ copy.platformColumn }}</th><th scope="col">{{ copy.rateColumn }}</th><th scope="col">{{ copy.modelsColumn }}</th></tr></thead>
            <tbody v-for="group in plazaGroups" :key="group.id">
              <tr class="rate-item" :class="{ selected: selectedGroupId === group.id }" @click="toggleGroup(group.id)">
                <th scope="row"><button type="button" :aria-expanded="selectedGroupId === group.id" :aria-controls="'group-' + group.id">
                  <BrandIcon :brand="platformBrand(group)" :size="19" />{{ group.name }}<Icon name="chevronDown" size="sm" />
                </button></th>
                <td>{{ platformLabel(platformBrand(group)) }}</td>
                <td>{{ formatRate(group.rate_multiplier) }}</td><td>{{ group.models.length }}</td>
              </tr>
              <tr v-show="selectedGroupId === group.id" :id="'group-' + group.id" class="model-list">
                <td colspan="4"><ul><li v-for="model in group.models" :key="model.name"><BrandIcon :brand="model.platform" :size="15" /><code>{{ model.name }}</code></li></ul></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="rate-actions">
          <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="hero-btn primary">{{ copy.pricingMore }}</router-link>
          <router-link to="/keys" class="hero-btn primary">{{ tr('创建密钥', 'Create a key') }}</router-link>
          <a class="hero-btn secondary" :href="docsLink('guide/pricing')" target="_blank" rel="noopener noreferrer">{{ tr('计费说明', 'Pricing guide') }}</a>
        </div>
      </section>

      <section class="wrap block steps">
        <h2>{{ tr('三步，', 'Three steps ') }}<span>{{ tr('拿到第一个回答。', 'to your first response.') }}</span></h2>
        <ol>
          <li v-for="(step, i) in steps" :key="i"><strong>{{ i + 1 }}</strong><h3>{{ step.title }}</h3><p>{{ step.text }}</p></li>
        </ol>
        <div class="guides">
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.viewDocs') }} ↗</a>
          <router-link to="/connect/cc-switch"><BrandIcon brand="cc-switch" :size="18" />CC Switch</router-link>
          <router-link to="/connect/magpie"><BrandIcon brand="magpie" :size="18" />magpie</router-link>
        </div>
      </section>

      <section id="faq" class="wrap block faq">
        <h2>{{ tr('你可能想问', 'Frequently asked questions') }}</h2>
        <details v-for="item in questions" :key="item.q">
          <summary>{{ item.q }}</summary>
          <p>{{ item.a }}</p>
        </details>
        <a :href="docsLink('guide/faq')" target="_blank" rel="noopener noreferrer">{{ tr('更多问题', 'More questions') }} ↗</a>
      </section>

      <section class="wrap closing">
        <h2>{{ tr('下一个想法，', 'Your next idea, ') }}<span>{{ tr('从一行代码开始。', 'one line at a time.') }}</span></h2>
        <p class="lead">{{ copy.description }}</p>
        <router-link :to="startPath" class="hero-btn primary">{{ startLabel }}</router-link>
      </section>
    </main>

    <footer v-if="compactHomeEnabled" class="compact-footer">&copy; {{ currentYear }} {{ siteName }}</footer>
    <footer v-else class="home-footer">
      <div class="wrap footer-main">
        <div class="footer-brand">
          <div class="home-brand">
            <span class="home-brand-symbol" aria-hidden="true"><img :src="siteLogo || BRAND_LOGO" alt="" class="home-brand-mark" /></span>
            <span>{{ siteName }}</span>
          </div>
          <p>{{ copy.footerDescription }}</p>
        </div>
        <nav class="footer-col" :aria-label="copy.footerProduct">
          <h3>{{ copy.footerProduct }}</h3>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza">{{ t('nav.modelPlaza') }}</router-link>
          <a href="#pricing">{{ copy.pricingTitle }}</a>
          <router-link to="/connect/cc-switch">{{ copy.footerConnect }}</router-link>
          <router-link to="/monitor">{{ copy.footerStatus }}</router-link>
        </nav>
        <nav class="footer-col" :aria-label="copy.footerResources">
          <h3>{{ copy.footerResources }}</h3>
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="docsLink('guide/pricing')" target="_blank" rel="noopener noreferrer">{{ copy.footerPricing }}</a>
          <a :href="docsLink('guide/faq')" target="_blank" rel="noopener noreferrer">{{ copy.footerFaq }}</a>
          <a :href="docsLink('ref/chat')" target="_blank" rel="noopener noreferrer">{{ copy.footerApiRef }}</a>
        </nav>
        <nav class="footer-col" :aria-label="copy.footerAccount">
          <h3>{{ copy.footerAccount }}</h3>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'">{{ isAuthenticated ? t('home.dashboard') : t('home.login') }}</router-link>
          <router-link v-if="canRegister" to="/register">{{ copy.footerRegister }}</router-link>
          <router-link to="/keys">{{ copy.footerKeys }}</router-link>
          <router-link to="/redeem">{{ copy.footerRedeem }}</router-link>
        </nav>
      </div>
      <div class="wrap footer-bottom">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div>
          <a :href="docsLink('')" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
        </div>
      </div>
      <div class="footer-word" aria-hidden="true">SSHZYU</div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import BrandIcon from '@/components/common/BrandIcon.vue'
import { sanitizeUrl } from '@/utils/url'
import { BRAND_LOGO, resolveBrandName, resolveBrandSubtitle } from '@/utils/brandIdentity'
import { getHomePricing, type HomePricingGroup } from '@/api/modelPlaza'

const { t, locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const siteName = computed(() => resolveBrandName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => resolveBrandSubtitle(appStore.cachedPublicSettings?.site_subtitle))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})
const copy = computed(() => (locale?.value || 'zh').startsWith('zh') ? {
  navigation: '主导航', welcome: '欢迎使用',
  description: '连接所需的模型，专注想做的事。',
  pauseMotion: '暂停页面动效', resumeMotion: '播放页面动效',
  pricingTitle: '实时倍率', pricingMore: '模型广场',
  groupColumn: '分组', platformColumn: '平台', rateColumn: '倍率', modelsColumn: '模型数',
  footerDescription: '一个 API 入口，连接 Claude、GPT、Gemini、DeepSeek 等主流模型。',
  footerProduct: '产品', footerConnect: '接入指南', footerStatus: '渠道状态',
  footerResources: '资源', footerPricing: '模型与价格', footerFaq: '常见问题', footerApiRef: 'API 参考',
  footerAccount: '账户', footerRegister: '注册', footerKeys: 'API 密钥', footerRedeem: '兑换余额',
} : {
  navigation: 'Main navigation', welcome: 'WELCOME TO',
  description: 'Connect to the models you need. Focus on what you create.',
  pauseMotion: 'Pause page animations', resumeMotion: 'Play page animations',
  pricingTitle: 'Live rates', pricingMore: 'Model plaza',
  groupColumn: 'Group', platformColumn: 'Platform', rateColumn: 'Rate', modelsColumn: 'Models',
  footerDescription: 'One API gateway for Claude, GPT, Gemini, DeepSeek and more.',
  footerProduct: 'Product', footerConnect: 'Connect guide', footerStatus: 'Channel status',
  footerResources: 'Resources', footerPricing: 'Models & pricing', footerFaq: 'FAQ', footerApiRef: 'API reference',
  footerAccount: 'Account', footerRegister: 'Register', footerKeys: 'API keys', footerRedeem: 'Redeem balance',
})
const plazaGroups = ref<HomePricingGroup[]>([])
const selectedGroupId = ref<number | null>(null)
function formatRate(value: number) {
  return Number.isFinite(value) ? `${value}×` : '—'
}
function platformBrand(group: HomePricingGroup) {
  return /seedream|seedance/i.test(group.name) ? 'bytedance' : group.platform
}
function platformLabel(platform: string) {
  return ({ openai: 'OpenAI', anthropic: 'Anthropic', gemini: 'Gemini', deepseek: 'DeepSeek', zhipu: 'GLM', kimi: 'Kimi', grok: 'Grok', kiro: 'Kiro', composite: 'Composite', bytedance: tr('字节跳动', 'ByteDance'), video: tr('字节跳动', 'ByteDance') } as Record<string, string>)[platform] || platform
}
function docsLink(path: string) {
  const base = docUrl.value || 'https://sshzyu.com/docs/'
  return `${base.replace(/\/?$/, '/')}${path}`
}
const motionPaused = ref(false)
const isDark = ref(document.documentElement.classList.contains('dark'))
const githubUrl = 'https://github.com/Wei-Shaw/sub2api'
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(() => appStore.cachedPublicSettings?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(() => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value))
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})
const currentYear = computed(() => new Date().getFullYear())
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark' || (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

const tr = (zh: string, en: string) => (locale?.value || 'zh').startsWith('zh') ? zh : en
const canRegister = computed(() => !isAuthenticated.value && appStore.cachedPublicSettings?.registration_enabled !== false)
const consolePath = computed(() => isAuthenticated.value ? dashboardPath.value : '/login')
const startPath = computed(() => canRegister.value ? '/register' : consolePath.value)
const startLabel = computed(() => isAuthenticated.value ? t('home.goToDashboard') : canRegister.value ? tr('创建账户', 'Create an account') : t('home.login'))
const themeLabel = computed(() => isDark.value ? t('home.switchToLight') : t('home.switchToDark'))
const motionLabel = computed(() => motionPaused.value ? copy.value.resumeMotion : copy.value.pauseMotion)
const sections = computed(() => [
  { href: '#code', title: tr('接入示例', 'Examples') },
  { href: models.value.length ? '#models' : '#pricing', title: tr('模型', 'Models') },
  { href: '#pricing', title: copy.value.pricingTitle },
  { href: '#faq', title: copy.value.footerFaq },
])
const menu = ref<HTMLDialogElement>()
const scrolled = ref(false)
const sampleFrame = ref<HTMLElement>()
const samplePanel = ref<HTMLElement>()
function updateScroll() {
  scrolled.value = window.scrollY > 32
  const frame = sampleFrame.value
  if (!frame) return
  const lean = Math.min(1, Math.max(0, (frame.getBoundingClientRect().top / window.innerHeight - .3) / .7))
  frame.style.setProperty('--lean', String(lean))
}

// The homepage endpoint is public even when the full model plaza requires sign-in.
const loadingRates = ref(false)
const ratesFailed = ref(false)
const models = computed(() => {
  const unique = new Map<string, HomePricingGroup['models'][number]>()
  for (const group of plazaGroups.value) {
    for (const model of group.models) unique.set(model.name, model)
  }
  return [...unique.values()]
})
async function loadPlaza() {
  if (loadingRates.value) return
  loadingRates.value = true
  ratesFailed.value = false
  try {
    const { groups } = await getHomePricing()
    plazaGroups.value = groups
      .filter(g => g.models?.length && g.name.trim().toLowerCase() !== 'sd')
      .sort((a, b) => a.rate_multiplier - b.rate_multiplier)
    if (!plazaGroups.value.some(g => g.id === selectedGroupId.value)) {
      selectedGroupId.value = plazaGroups.value[0]?.id ?? null
    }
  } catch {
    ratesFailed.value = true
  } finally {
    loadingRates.value = false
  }
}

const protocols = ['OpenAI', 'Anthropic', 'Gemini']
const protocol = ref(0)
const apiRoot = computed(() => {
  const url = sanitizeUrl(appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || '')
  return (url || 'https://sshzyu.com').replace(/(?:\/v1(?:beta)?)?\/?$/, '')
})
const examples = computed(() => {
  const match = (platform: string, pattern: RegExp) => models.value.find(m => m.platform === platform && pattern.test(m.name))?.name
  return [match('openai', /^gpt-[0-9]/i), match('anthropic', /^claude-sonnet/i) || match('anthropic', /^claude-/i), match('gemini', /^gemini-.*image/i) || match('gemini', /^gemini-/i)]
})
const exampleGroup = computed(() => plazaGroups.value.find(g => g.models.some(m => m.name === examples.value[protocol.value])))
const snippet = computed(() => {
  const model = examples.value[protocol.value]
  const id = model ? JSON.stringify(model) : 'os.environ["MODEL_ID"]'
  const base = JSON.stringify(apiRoot.value)
  const task = tr('用 Python 写一个去重函数，保留原顺序。', 'Remove duplicates in Python while preserving order.')
  if (protocol.value === 1) return `import os
from anthropic import Anthropic

client = Anthropic(
    base_url=${base},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.messages.create(
    model=${id}, max_tokens=1024,
    messages=[{"role": "user", "content": "${task}"}],
)
print(reply.content[0].text)`
  if (protocol.value === 2) {
    const image = model?.includes('image')
    const prompt = image ? tr('为代码编辑器画一个蓝色的像素图标。', 'Draw a blue pixel icon for a code editor.') : task
    return `import os
from google import genai

client = genai.Client(
    http_options={"base_url": ${base}},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.models.generate_content(
    model=${id},
    contents="${prompt}",
)
${image ? 'for part in reply.parts:\n    if part.inline_data:\n        part.as_image().save("icon.png")' : 'print(reply.text)'}`
  }
  return `import os
from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(apiRoot.value + '/v1')},
    api_key=os.environ["SSHZYU_API_KEY"],
)

reply = client.chat.completions.create(
    model=${id},
    messages=[{"role": "user", "content": "${task}"}],
)
print(reply.choices[0].message.content)`
})
const codeLines = computed(() => snippet.value.split('\n').map(line => ({
  highlight: /^(base_url|api_key|http_options)=/.test(line.trimStart()),
  parts: line.split(/("(?:[^"\\]|\\.)*"|\b(?:import|from|if|for|in|print)\b)/g).map((value, i) => ({
    value, kind: i % 2 ? value.startsWith('"') ? 'literal' : 'keyword' : '',
  })),
})))
function moveTab(event: KeyboardEvent) {
  const count = protocols.length
  const next = ({ ArrowLeft: (protocol.value + count - 1) % count, ArrowRight: (protocol.value + 1) % count, Home: 0, End: count - 1 } as Record<string, number>)[event.key]
  if (next === undefined) return
  event.preventDefault()
  protocol.value = next
  document.getElementById('protocol-' + next)?.focus()
}
const copied = ref<'ok' | 'manual' | ''>('')
const copyLabel = computed(() => copied.value === 'ok' ? tr('已复制', 'Copied') : tr('复制', 'Copy'))
let clearCopy: number | undefined
watch(snippet, () => {
  copied.value = ''
  if (samplePanel.value) samplePanel.value.scrollLeft = 0
})
async function copyExample() {
  const code = snippet.value
  try {
    await navigator.clipboard.writeText(code)
    if (code !== snippet.value) return
    copied.value = 'ok'
  } catch {
    if (!samplePanel.value) return
    window.getSelection()?.selectAllChildren(samplePanel.value)
    copied.value = document.execCommand('copy') ? 'ok' : 'manual'
  }
  window.clearTimeout(clearCopy)
  clearCopy = window.setTimeout(() => { copied.value = '' }, 2300)
}

onMounted(() => {
  initTheme()
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
  if (!compactHomeEnabled.value && !hasHomeContent.value) void loadPlaza()
  updateScroll()
  window.addEventListener('scroll', updateScroll, { passive: true })
  window.addEventListener('resize', updateScroll)
})
onUnmounted(() => {
  window.clearTimeout(clearCopy)
  window.removeEventListener('scroll', updateScroll)
  window.removeEventListener('resize', updateScroll)
})

const bentoTracks = computed(() => {
  const available = models.value
  if (!available.length) return []
  return [0, 1, 2].map(row => {
    const items = available.filter((_, index) => index % 3 === row)
    const pool = items.length ? items : available
    const track = Array.from({ length: Math.max(6, pool.length) }, (_, i) => pool[i % pool.length])
    return [...track, ...track]
  })
})
function bentoLight(event: PointerEvent) {
  if (event.pointerType !== 'mouse' || !(event.target instanceof Element)) return
  const card = event.target.closest<HTMLElement>('article')
  if (!card) return
  const rect = card.getBoundingClientRect()
  card.style.setProperty('--spot-x', (event.clientX - rect.left) + 'px')
  card.style.setProperty('--spot-y', (event.clientY - rect.top) + 'px')
}

// Group the public catalog by provider for the interactive model preview.
const orbitPlatforms = computed(() => {
  const providers = new Map<string, string[]>()
  for (const model of models.value) {
    const brand = /^seed(?:ance|ream)/i.test(model.name) ? 'bytedance' : model.platform
    if (!brand) continue
    const names = providers.get(brand) ?? []
    if (names.length < 3) names.push(model.name)
    providers.set(brand, names)
  }
  return Array.from(providers, ([brand, names]) => ({ brand, names }))
})
const orbitStage = ref<HTMLElement | null>(null)
const orbitDust = ref<HTMLCanvasElement | null>(null)
const orbitActive = ref('')
const orbitRadii = [50, 75, 100]
let orbitDrag: { id: number; x: number; start: number } | null = null
let orbitAngle = 0
let orbitMoved = false
let paintOrbit = () => {}

function startOrbitDrag(event: PointerEvent) {
  if (event.button !== 0 || !event.isPrimary) return
  orbitMoved = false
  orbitDrag = { id: event.pointerId, x: event.clientX, start: orbitAngle }
}
function moveOrbitDrag(event: PointerEvent) {
  if (!orbitDrag || event.pointerId !== orbitDrag.id || !orbitStage.value) return
  const dx = event.clientX - orbitDrag.x
  if (!orbitMoved && Math.abs(dx) < 5) return
  orbitActive.value = ''
  if (!orbitMoved) orbitStage.value.setPointerCapture(event.pointerId)
  orbitMoved = true
  orbitAngle = orbitDrag.start + dx * 5 / Math.min(orbitStage.value.clientWidth, 920)
  paintOrbit()
}
function stopOrbitDrag(event: PointerEvent) {
  if (orbitDrag?.id === event.pointerId) orbitDrag = null
}
function hoverOrbitNode(event: PointerEvent, brand: string) {
  if (event.pointerType === 'mouse' && !orbitDrag) orbitActive.value = brand
}
function openOrbitNode(event: MouseEvent, brand: string) {
  if (orbitMoved && event.detail) return
  const toggle = !event.detail || (event as PointerEvent).pointerType === 'touch'
  orbitActive.value = orbitActive.value === brand && toggle ? '' : brand
}

// Draw the dust just once, then project the moving nodes along the same three ellipses.
watch(orbitStage, (stage, _, cleanup) => {
  if (!stage || typeof ResizeObserver === 'undefined' || typeof IntersectionObserver === 'undefined') return
  const plane = stage.querySelector<HTMLElement>('.orbit-plane')!
  const dust = orbitDust.value?.getContext('2d')
  if (dust) {
    dust.fillStyle = '#3685eb'
    for (let i = 0; i < 5600; i++) {
      const a = Math.random() * Math.PI * 2
      const r = 380 + Math.pow(Math.random(), 3) * 210 - Math.random() * 80 + 35 * Math.sin(a * 2)
      const size = 0.6 + Math.random() * 1.8
      dust.globalAlpha = Math.random() * .72
      dust.fillRect(600 + r * Math.cos(a), 600 + r * Math.sin(a), size, size)
    }
  }
  let frame = 0, previous = 0, visible = false
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)')
  const nodes = plane.getElementsByTagName('button')
  let width = 0, height = 0
  paintOrbit = () => {
    for (let i = 0; i < nodes.length; i++) {
      const ring = i % 3
      const count = Math.ceil((nodes.length - ring) / 3)
      const a = orbitAngle + [.24, 1.29, .76][ring] + Math.floor(i / 3) * 2 * Math.PI / count
      const radius = orbitRadii[ring] / 200
      const x = width * radius * Math.cos(a)
      const y = height * radius * Math.sin(a)
      const scale = .88 + .12 * Math.sin(a)
      const node = nodes[i]
      node.style.transform = `translate(-50%,-50%) translate(${x}px,${y}px) rotate(-7deg) scale(${scale})`
      node.classList.toggle('orbit-right', x > width * .22)
      node.classList.toggle('orbit-left', x < -width * .22)
      node.classList.toggle('orbit-bottom', y > height * .15)
    }
  }
  function animate(now: number) {
    frame = 0
    if (!visible || orbitActive.value || motionPaused.value || reduced.matches) return
    if (!orbitDrag && now - previous >= 30) {
      orbitAngle += Math.min(50, now - previous) * .0001
      previous = now
      paintOrbit()
    }
    frame = requestAnimationFrame(animate)
  }
  function resumeOrbit() {
    if (!frame) frame = requestAnimationFrame(animate)
  }
  const resize = new ResizeObserver(() => {
    width = plane.clientWidth
    height = plane.clientHeight
    paintOrbit()
  })
  const visibility = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting
    resumeOrbit()
  })
  visibility.observe(stage)
  resize.observe(plane)
  reduced.addEventListener('change', resumeOrbit)
  const stop = watch([motionPaused, orbitActive, orbitPlatforms], () => { paintOrbit(); resumeOrbit() }, { flush: 'post' })
  cleanup(() => {
    stop()
    visibility.disconnect()
    resize.disconnect()
    reduced.removeEventListener('change', resumeOrbit)
    cancelAnimationFrame(frame)
    paintOrbit = () => {}
  })
}, { flush: 'post' })

function toggleGroup(id: number) {
  selectedGroupId.value = selectedGroupId.value === id ? null : id
}
const featuredVendors = computed(() => orbitPlatforms.value.slice(0, 6).map(({ brand, names }) => {
  const name = names.find(n => !n.includes('review')) || names[0]
  const groupId = plazaGroups.value.find(g => g.models.some(m => m.name === name))?.id ?? null
  return { brand, name, groupId }
}))
const steps = computed(() => [
  { title: tr('登录账户', 'Sign in'), text: tr('进入控制台，查看余额和可用分组。', 'Open your dashboard to check your balance and available groups.') },
  { title: tr('创建密钥', 'Create a key'), text: tr('选好模型所在的分组，把密钥保存到环境变量 SSHZYU_API_KEY。', 'Choose a group for your model. Store the key in SSHZYU_API_KEY.') },
  { title: tr('发送请求', 'Send a request'), text: tr('安装对应的 Python SDK，复制上方示例，换成你的问题。', 'Install the Python SDK, copy the example above and add your prompt.') },
])
const questions = computed(() => [
  { q: tr('现有项目要改多少代码？', 'How much code do I need to change?'), a: tr('如果项目已使用兼容的 SDK，先替换请求地址、密钥和模型名。切换接口协议时，按文档调整请求和返回值的格式。', 'With a compatible SDK, start with the base URL, key and model name. If you change protocols, check the request and response formats in the docs.') },
  { q: tr('一把密钥能用哪些模型？', 'Which models can I use with my key?'), a: tr('在实时倍率表里找到创建密钥时选的分组，点击分组名就能看到模型列表。换到其他分组时，请使用对应的密钥。', 'Expand the group you chose when creating the key in the live rates table. Use a matching key for other groups.') },
  { q: tr('倍率和费用有什么关系？', 'How does the multiplier affect cost?'), a: tr('按量计费时，先按模型单价和用量算出基础费用，再应用分组倍率。图片、视频等按次计价的模型，请查看对应价卡。', 'Usage charges depend on the model price and consumption, adjusted by the group multiplier. Check the rate card for per-request image and video pricing.') },
  { q: tr('Base URL 要不要带 /v1？', 'Should my base URL include /v1?'), a: tr(`OpenAI SDK 填 ${apiRoot.value}/v1。Anthropic 和 Gemini 原生 SDK 填 ${apiRoot.value}，由 SDK 补齐路径。`, `Use ${apiRoot.value}/v1 for the OpenAI SDK. Native Anthropic and Gemini SDKs append their own paths to ${apiRoot.value}.`) },
  { q: tr('提示找不到模型怎么办？', 'Why is my model unavailable?'), a: tr('对照分组下的完整模型名，检查大小写和版本后缀，再确认密钥所属的分组和接口协议是否匹配。', 'Check the full model ID including its case and version suffix. Confirm that the key group and API protocol match.') },
  { q: tr('在哪里查每次调用的用量？', 'Where can I see usage for each request?'), a: tr('登录控制台，打开使用记录，按时间、密钥或模型筛选，查看单次请求的用量和费用。', 'Open Usage in your dashboard and filter by time, key or model to see individual requests and charges.') },
])

</script>

<style scoped>

/* Page layout and theme */
.brand-home {
  --home-canvas: #fafaf8;
  --home-soft: #f1f2f4;
  --home-ink: #111216;
  --home-muted: #595e68;
  --home-accent: #1264db;
  --home-line: #dfe1e6;
  --panel: #fff;
  --mono: 'Rain Mono', Consolas, 'Microsoft YaHei', monospace;
  --lift: 0 18px 36px -22px #172b502e, 0 4px 10px -6px #172b5012;
  --tint: color-mix(in srgb, var(--home-accent) 8%, transparent);
  min-height: 100vh;
  color: var(--home-ink);
  background: var(--home-canvas);
  font-family: 'Rain Geist', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  -webkit-font-smoothing: antialiased;
}
:global(.dark .brand-home) {
  --home-canvas: #09090b;
  --home-soft: #1b1c20;
  --home-ink: #fafafa;
  --home-muted: #a6a9b4;
  --home-accent: #5aa1ff;
  --home-line: #2c2d32;
  --panel: #141417;
  --lift: 0 24px 46px -25px #0009;
}
.wrap { width: min(100%, 1152px); margin-inline: auto; padding-inline: 24px; }
.block { padding-block: 112px; }
.brand-home [id] { scroll-margin-top: 84px; }
.brand-home h1, .brand-home h2 { font-family: 'Rain Archivo', 'PingFang SC', 'Microsoft YaHei', sans-serif; font-weight: 600; line-height: 1.42; letter-spacing: -.045em; text-wrap: balance; overflow-wrap: anywhere; }
.brand-home h2 { font-size: 48px; }
.brand-home h2 > span, .hero-intro h1 > span + span { color: var(--home-accent); }
.brand-home h2, .hero-intro h1 { transform: skewX(-5deg); }
.lead { max-width: 672px; margin-top: 16px; color: var(--home-muted); font-size: 18px; line-height: 32px; text-wrap: pretty; }
.brand-home code { font-family: var(--mono); }
.brand-home :is(a, button, summary, pre):focus-visible { outline: 2px solid var(--home-accent); outline-offset: 3px; }
.brand-home button, .brand-home summary { cursor: pointer; }
.brand-home button:disabled { cursor: wait; opacity: .65; }
.brand-home ::selection { color: var(--home-ink); background: color-mix(in srgb, var(--home-accent) 26%, transparent); }

/* Condense the fixed-width navigation on scroll. */
.home-header { position: sticky; top: 0; z-index: 20; height: 56px; padding: 8px 16px 0; }
.home-nav, .home-nav-actions, .nav-links, .home-icon-link, .home-nav-console, .home-brand, .drawer-head { display: flex; align-items: center; }
.home-nav { margin-inline: auto; width: 100%; max-width: 1800px; height: 48px; padding: 0 18px; border-radius: 30px; gap: 32px; border: 1px solid transparent; font-size: 14px; font-weight: 500; transition: max-width .45s, background .35s, box-shadow .35s, border-color .35s; }
.floating .home-nav { max-width: 992px; border-color: var(--home-line); background: color-mix(in srgb, var(--home-canvas) 85%, transparent); backdrop-filter: blur(20px); box-shadow: var(--lift); }
.home-brand { gap: 10px; font-size: 18px; font-weight: 650; letter-spacing: -.04em; white-space: nowrap; }
.home-brand-symbol { position: relative; flex: none; display: flex; border-radius: 9px; animation: brand-breathe 4.8s ease-in-out infinite; }
.home-brand-symbol::after { content: ''; position: absolute; inset: 0; border-radius: inherit; background: linear-gradient(110deg, transparent 20%, #ffffff50 48%, transparent 75%); background-size: 300% 100%; animation: brand-sheen 4.8s ease-in-out infinite; }
.home-brand-mark { width: 30px; height: 30px; object-fit: contain; border-radius: 9px; }
.home-nav-actions { margin-left: auto; gap: 4px; }
.nav-links { gap: 24px; }
.nav-links a, .sign-in { padding-block: 10px; }
.nav-links a:hover, .sign-in:hover, .home-drawer a:hover { color: var(--home-accent); }
.sign-in { margin: 0 12px; }
.home-icon-link { width: 36px; height: 36px; justify-content: center; border-radius: 50%; }
.home-icon-link:hover { background: var(--home-soft); }
.home-motion-toggle svg { width: 16px; height: 16px; }
.home-nav-console { min-height: 32px; margin-left: 4px; gap: 8px; padding: 0 14px; color: var(--home-canvas); background: var(--home-ink); border-radius: 10px; }
.home-nav-console:hover { opacity: .8; }
.home-user-initial { border: 1px solid currentColor; border-radius: 50%; width: 18px; line-height: 16px; font-size: 10px; text-align: center; }
.mobile-menu { display: none; }
.home-drawer { margin: 0; width: min(300px, 85vw); height: 100dvh; max-height: none; background: var(--home-canvas); color: var(--home-ink); }
.home-drawer::backdrop { background: #09090b70; }
.home-drawer > div { padding: 16px 22px; }
.drawer-head { justify-content: space-between; font-size: 19px; font-weight: 650; margin-bottom: 24px; }
.home-drawer nav a { display: block; padding-block: 15px; border-bottom: 1px solid var(--home-line); }

/* Brand and code sample */
.home-hero, .scene { position: relative; isolation: isolate; }
.home-hero { text-align: center; padding: clamp(40px, 6vh, 64px) 0 72px; }
.sky::before, .scene::before { content: ''; position: absolute; inset: 0; z-index: -1; pointer-events: none; mask-size: cover; mask-position: center; }
.sky::before { top: -56px; height: 736px; opacity: .22; background: radial-gradient(ellipse at center top, var(--home-accent) 0%, transparent 75%); }
.hero-emblem { margin: 0 auto 5px; width: 136px; height: 94px; display: grid; place-items: center; }
.hero-emblem svg { width: 100%; height: 100%; overflow: visible; }
.hero-custom-logo { width: 78px; height: 78px; object-fit: contain; animation: brand-breathe 4.8s ease-in-out infinite; }
.emblem-orbit, .emblem-tick { stroke: var(--home-line); stroke-width: 1; }
.emblem-primary { stroke: var(--home-ink); stroke-width: 7; stroke-linecap: round; stroke-dasharray: 470; animation: emblem-draw 1000ms 100ms both; }
.emblem-secondary { stroke: var(--home-ink); stroke-opacity: .28; stroke-width: 2; stroke-linecap: round; }
.emblem-node { fill: var(--home-accent); }
.emblem-satellite { fill: var(--home-accent); transform-origin: 190px 132px; animation: emblem-orbit 16s linear infinite; }
.emblem-orbit-trail { stroke: var(--home-accent); stroke-width: 1.5; stroke-linecap: round; opacity: .38; }
.emblem-node-ring { fill: none; stroke: var(--home-accent); stroke-width: 1; transform-box: fill-box; transform-origin: center; animation: emblem-signal 4.8s ease-out infinite; }
.hero-welcome { color: var(--home-muted); letter-spacing: .16em; font-size: 14px; font-weight: 500; }
.hero-intro h1 { margin-block: 6px 16px; font-size: clamp(42px, 5vw, 72px); line-height: 1.3; }
.hero-intro h1 span { display: inline-block; animation: resolve .95s .08s cubic-bezier(.16,1,.3,1) backwards; }
.hero-intro h1 span + span { animation-delay: .33s; }
@keyframes resolve { from { opacity: 0; filter: blur(16px); transform: translateY(.35em); } }
.hero-description { color: var(--home-muted); font-size: 20px; line-height: 32px; }
.hero-actions, .rate-actions, .guides { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; margin-top: 36px; }
.hero-actions { justify-content: center; }
.hero-btn, .home-primary-action { display: inline-flex; justify-content: center; align-items: center; gap: 10px; padding-inline: 28px; min-height: 44px; border-radius: 999px; font-size: 15px; font-weight: 600; transition: box-shadow .22s, transform .22s; }
.primary, .home-primary-action { background: var(--home-ink); color: var(--home-canvas); box-shadow: inset 0 0 9px #468aff66, 0 4px 14px -9px var(--home-accent); }
.secondary { background: var(--panel); border: 1px solid var(--home-line); }
.hero-actions .secondary { padding: 0 9px 0 21px; }
.secondary > span { display: grid; place-items: center; width: 28px; height: 28px; border: 1px solid var(--home-line); border-radius: 50%; transform: rotate(-45deg); }
.hero-btn:hover { transform: translateY(-2px); box-shadow: 0 7px 18px -11px var(--home-accent), inset 0 0 12px #468aff50; }
.hero-btn:active { transform: scale(.98); }
.sample-frame { margin: 48px auto 0; max-width: 896px; perspective: 1100px; text-align: left; }
.sample-card { border: 1px solid color-mix(in srgb, var(--home-accent) 24%, var(--home-line)); border-radius: 18px; box-shadow: 0 40px 90px -43px color-mix(in srgb, var(--home-accent) 34%, transparent), var(--lift); overflow: hidden; background: linear-gradient(115deg, var(--panel), color-mix(in srgb, var(--home-accent) 3%, var(--panel))); transform-origin: 50% 0; transform: scale(calc(1 - var(--lean, 0) * .05)) rotateX(calc(var(--lean, 0) * 16deg)); }
.sample-bar, .sample-bar [role=tablist], .sample-bar button { display: flex; align-items: center; }
.sample-bar { padding: 8px 12px; gap: 8px; justify-content: space-between; border-bottom: 1px solid var(--home-line); }
.sample-bar [role=tablist] { gap: 4px; }
.sample-bar button { padding-inline: 12px; border-radius: 8px; min-height: 36px; gap: 6px; font-size: 14px; font-weight: 500; color: var(--home-muted); }
.sample-bar button:hover { color: var(--home-ink); }
.sample-bar button[aria-selected=true] { background: var(--home-soft); color: var(--home-ink); }
.sample-card pre { margin: 0; padding: 20px 0; overflow-x: auto; font: 14px/32px var(--mono); }
.sample-card code { display: block; min-width: max-content; }
.sample-line { display: block; padding-inline: 22px; }
.highlighted { background: var(--tint); box-shadow: inset 2px 0 var(--home-accent); }
.keyword { color: var(--home-accent); }
.literal { color: #156675; }
:global(.dark .sample-line .literal) { color: #82d2dd; }
.sample-note { font-size: 13px; line-height: 22px; margin-top: 22px; color: var(--home-muted); }
.sample-note a, .guides a, .faq a, .rate-caption button { display: inline-flex; align-items: center; gap: 6px; color: var(--home-accent); }
.sample-note a:hover, .guides a:hover, .faq a:hover { text-decoration: underline; text-underline-offset: 4px; }

/* Feature grid */
.bento-features { text-align: center; }
.bento-grid {
  --tint: color-mix(in srgb,var(--home-accent) 13%, transparent);
  --edge: 1px solid var(--home-line);
  display: grid; grid-template-columns: repeat(12,minmax(0,1fr)); gap: 20px; margin-top: 48px; text-align: left;
}
.bento-grid article {
  position: relative; overflow: hidden; display: flex; flex-direction: column; min-width: 0; grid-column: span 6;
  border: var(--edge); border-radius: 20px; background: var(--panel); transition: border-color .26s, transform .26s, box-shadow .26s;
}
.bento-grid article::before {
  content: ''; position: absolute; inset: 0; pointer-events: none; opacity: 0; transition: opacity .3s;
  background: radial-gradient(270px circle at var(--spot-x,50%) var(--spot-y,50%),var(--tint),transparent);
}
@media (hover: hover) {
  .bento-grid article:hover { border-color: color-mix(in srgb,var(--home-accent) 45%,var(--home-line)); transform: translateY(-3px); box-shadow: 0 18px 40px -24px var(--tint); }
  .bento-grid article:hover::before { opacity: 1; }
}
.bento-features article:nth-child(3) { grid-column: span 5; }
.bento-features article:nth-child(4) { grid-column: span 4; }
.bento-features article:nth-child(5) { grid-column: span 3; }
.bento-features article:nth-child(-n+2) { min-height: 288px; background: radial-gradient(ellipse at top right,var(--tint),transparent 80%),var(--panel); }
.bento-features article:nth-child(2) { background: radial-gradient(ellipse at bottom left,var(--tint),transparent 90%),var(--panel); }
.bento-features h3 { padding: 28px 28px 0; font-size: 20px; font-weight: 600; line-height: 28px; }
.bento-features article p { padding: 8px 28px 12px; color: var(--home-muted); line-height: 28px; }
.bento-strips, .bento-wire, .bento-tags { display: flex; flex: 1; justify-content: center; align-items: center; }
.bento-strips { flex-direction: column; align-items: flex-start; gap: 12px; padding: 16px 0; overflow: hidden; }
.bento-strips > div { display: flex; width: max-content; animation: bento-scroll 46s linear infinite; }
.bento-strips > div:nth-child(2) { animation-duration: 55s; animation-direction: reverse; }
.bento-strips > div:nth-child(3) { animation-duration: 64s; }
.bento-strips:hover > div { animation-play-state: paused; }
.bento-strips span, .bento-tags span, .bento-wire code, .bento-slip { display: inline-flex; align-items: center; gap: 12px; padding: 0 14px; border: var(--edge); border-radius: 12px; background: var(--panel); font-size: 14px; font-weight: 500; white-space: nowrap; height: 42px; }
.bento-strips span { margin-right: 12px; }
.bento-fallback { margin: auto; color: var(--home-accent); }
.bento-wire { position: relative; min-height: 180px; color: var(--home-accent); }
.bento-wire > svg { position: absolute; width: 100%; height: 150px; }
.bento-wire path:first-child { opacity: .2; }
.bento-wire path:last-child { stroke-dasharray: 140 670; animation: bento-wire 4s linear infinite; }
.bento-wire code { position: relative; font-family: var(--mono); font-weight: 400; border-radius: 999px; padding: 0 24px; height: 50px; color: var(--home-ink); background: var(--home-canvas); box-shadow: 0 0 0 5px var(--tint); }
.bento-wire code svg, .bento-command span { color: var(--home-accent); }
.bento-command { margin: auto 0; padding: 8px 28px 28px; font: 12.5px/24px var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; color: var(--home-muted); }
.bento-wallet { position: relative; margin: auto auto 22px; width: min(84%,300px); height: 250px; }
.bento-slip { position: absolute; left: 8%; width: 84%; height: 130px; align-items: flex-start; padding: 15px; background: var(--home-canvas); opacity: 0; animation: bento-drop 10.2s ease-in-out infinite; }
.bento-credit {
  position: absolute; inset: auto 0 0; display: flex; align-items: center; justify-content: space-between; padding: 18px; height: 162px; border-radius: 16px;
  color: white; background: repeating-linear-gradient(65deg,transparent 0 8px,#ffffff09 9px),linear-gradient(130deg,#174a92,#172333 75%); box-shadow: 0 12px 30px -10px #08173555;
}
.bento-credit::after { content: ''; position: absolute; inset: 0; background: linear-gradient(120deg,transparent 30%,#ffffff28,transparent 70%) 160% 0/250% 100%; animation: bento-sheen 6.5s infinite; }
.bento-credit strong { position: absolute; top: 15px; font-size: 20px; letter-spacing: -.03em; }
.bento-credit i { width: 38px; height: 29px; border: 1px solid #fff8; border-radius: 6px; background: linear-gradient(90deg,transparent 25%,#495769 26% 28%,transparent 29% 71%,#495769 72% 74%,transparent 75%), repeating-linear-gradient(#c5d3e3 0 8px,#798797 8px 9px); }
.bento-credit code, .bento-credit div { position: absolute; bottom: 16px; font-size: 12px; }
.bento-credit div { right: 16px; display: flex; }
.bento-credit span { display: grid; place-items: center; margin-left: -7px; width: 28px; height: 28px; border-radius: 50%; background: var(--home-canvas); border: var(--edge); }
.bento-tags { flex-wrap: wrap; align-content: center; justify-content: flex-start; gap: 10px; padding: 16px 28px 28px; }
.bento-tags span { border-radius: 999px; }
@keyframes bento-scroll { to { transform: translateX(-50%); } }
@keyframes bento-wire { from { stroke-dashoffset: 140; } to { stroke-dashoffset: -670; } }
@keyframes bento-drop { 0% { opacity: 0; transform: translateY(-10px); } 4%,18% { opacity: 1; transform: none; } 25%,100% { opacity: 0; transform: translateY(90px); } }
@keyframes bento-sheen { 35%,100% { background-position: -60% 0; } }

/* Management illustrations */
.bento-admin { grid-template-columns: repeat(4,minmax(0,1fr)); grid-auto-flow: dense; grid-auto-rows: minmax(216px,auto); gap: 16px; }
.bento-admin article { grid-column: span 1; border-radius: 24px; padding: 20px; box-shadow: 0 16px 30px -20px rgb(15 23 42 / .2); background: linear-gradient(var(--panel),var(--home-soft)); }
.bento-admin article.bento-large { grid-area: span 2 / span 2; min-height: 448px; }
.bento-admin h3 { margin-top: 12px; font-size: 17px; font-weight: 600; line-height: 24px; letter-spacing: -.01em; }
.bento-admin article p, .bento-note { margin-top: 4px; font-size: 14px; line-height: 20px; color: var(--home-muted); }
.bento-note { margin-top: 20px; }
.bento-chart { flex: 1; font-size: 12px; line-height: 16px; color: var(--home-muted); }
.bento-chart strong { font-size: 16px; color: var(--home-ink); font-weight: 600; }
.bento-chart svg, .bento-chart > div { width: 100%; height: 86px; margin-top: 12px; display: flex; align-items: flex-end; gap: 5px; color: var(--home-accent); }
.bento-chart path:last-child { stroke-dasharray: 1; animation: bento-line 1.1s ease-out both; }
.bento-chart i { flex: 1; border-radius: 3px 3px 0 0; background: var(--tint); transform-origin: bottom; animation: bento-grow .76s ease-out both; }
.bento-chart i:nth-child(6) { background: currentColor; }
.bento-admin article:hover .bento-chart i { animation-name: bento-grow-hover; }
.bento-admin article:hover .bento-chart path:last-child { animation-name: bento-line-hover; }
.bento-art, .bento-hub { flex: 1; display: flex; flex-direction: column; justify-content: center; gap: 8px; font-size: 12px; }
.bento-art > div { position: relative; border: var(--edge); border-radius: 12px; background: color-mix(in srgb,var(--home-ink) 2%,transparent); }
.bento-editor { padding: 16px; }
.bento-editor strong { display: block; margin-bottom: 18px; font-family: var(--mono); }
.bento-editor i { display: block; margin: 10px 0; height: 6px; background: var(--home-line); border-radius: 6px; }
.bento-editor i:nth-child(5) { margin-bottom: 18px; background: var(--tint); }
.bento-editor span { position: absolute; top: 55%; left: 54%; background: var(--home-accent); color: white; border-radius: 6px; padding: 2px 8px; font-size: 10px; animation: bento-cursor 9s ease-in-out infinite; }
.bento-editor span::before { content: ''; position: absolute; top: -10px; left: -10px; width: 12px; height: 14px; clip-path: polygon(0 0,100% 55%,54% 62%,30% 100%); background: inherit; }
.bento-editor span:last-child { top: 37%; left: 23%; background: #737681; animation-delay: -4.5s; }
.bento-art .bento-call, .bento-art .bento-setting { display: flex; padding: 8px 12px; box-shadow: 0 4px 10px -6px rgb(0 0 0 / .2); background: var(--panel); }
.bento-call { flex-direction: column; }
.bento-call code, .bento-sequence code { font: 11px/1.4 var(--mono); color: var(--home-muted); overflow-wrap: anywhere; }
.bento-sequence { padding: 0 14px; }
.bento-sequence div { display: flex; align-items: center; gap: 10px; min-height: 35px; animation: bento-flow 5s infinite; }
.bento-sequence div::before { content: '✓'; display: grid; place-items: center; width: 14px; height: 14px; color: white; background: var(--home-accent); border-radius: 50%; font-size: 10px; }
.bento-sequence code { margin-left: auto; }
.bento-hub { display: grid; grid-template-columns: repeat(2,1fr); justify-items: center; align-items: center; position: relative; }
.bento-hub::before, .bento-hub::after { content: ''; width: 58%; position: absolute; left: 21%; top: 50%; border-top: var(--edge); transform: rotate(25deg); }
.bento-hub::after { transform: rotate(-25deg); }
.bento-hub span, .bento-hub b { z-index: 1; display: grid; place-items: center; width: 28px; height: 28px; border-radius: 9px; background: var(--panel); border: var(--edge); box-shadow: 0 3px 8px #0001; }
.bento-hub b { position: absolute; width: 34px; height: 34px; place-self: center; font-size: 20px; font-weight: 700; }
.bento-setting { align-items: center; justify-content: space-between; }
.bento-setting::after { content: ''; width: 26px; height: 14px; border-radius: 99px; background: radial-gradient(circle at 7px 50%,white 5px,transparent 6px) 0 0 / 14px 14px no-repeat, var(--home-muted); animation: bento-switch 5s infinite; }
.bento-setting + .bento-setting::after { animation-delay: .52s; }
@keyframes bento-line { from { stroke-dashoffset: 1; } }
@keyframes bento-line-hover { from { stroke-dashoffset: 1; } }
@keyframes bento-grow { from { transform: scaleY(.1); } }
@keyframes bento-grow-hover { from { transform: scaleY(.1); } }
@keyframes bento-cursor { 35% { transform: translate(20%,20px); } 65% { transform: translate(-40%,12px); } }
@keyframes bento-flow { 0%,100% { opacity: .4; } 12%,65% { opacity: 1; } }
@keyframes bento-switch { 20%,70% { background-position: 12px 0; background-color: var(--home-accent); } }
@media (max-width: 1023px) {
  .bento-features article:nth-child(3) { grid-column: span 12; }
  .bento-features article:nth-child(n+4) { grid-column: span 6; }
  .bento-admin { grid-template-columns: repeat(2,minmax(0,1fr)); }
}
@media (max-width: 767px) {
  .bento-grid { grid-template-columns: minmax(0,1fr); }
  .bento-grid article:nth-child(n) { grid-column: 1; }
  .bento-tags { min-height: 176px; }
}
.motion-paused .bento-slip:first-child { opacity: 1; transform: none; }
@media (prefers-reduced-motion: reduce) {
  .bento-slip:first-child { opacity: 1; }
  .bento-grid article:hover { transform: none; }
}

.model-orbit { position: relative; isolation: isolate; overflow: clip; padding-top: 80px; }
.orbit-intro { position: relative; z-index: 2; pointer-events: none; text-align: center; }
.orbit-intro .lead { max-width: 34em; margin: 16px auto 0; text-wrap: balance; }
.orbit-stage { position: relative; height: 480px; touch-action: pan-y; cursor: grab; user-select: none; background: radial-gradient(ellipse 47% 42% at 50% 50%, color-mix(in srgb, var(--home-accent) 10%, transparent), transparent); }
.orbit-stage:active { cursor: grabbing; }
.orbit-plane { position: absolute; top: 50%; left: 50%; width: min(81%, 530px); height: min(76vw, 372px); transform: translate(-50%, -50%) rotate(7deg); pointer-events: none; }
.orbit-plane canvas { position: absolute; inset: -9%; width: 118%; height: 118%; }
.orbit-plane i, .orbit-symbol { position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%); }
.orbit-plane i { border: 1px solid color-mix(in srgb, var(--home-accent) 23%, transparent); border-radius: 50%; }
.orbit-plane i:nth-of-type(3) { outline: 1px dashed color-mix(in srgb, var(--home-accent) 15%, transparent); outline-offset: 9px; }
.orbit-symbol { width: 22%; max-height: 34%; color: var(--home-accent); transform: translate(-50%, -50%) rotate(-7deg); }
.orbit-node { position: absolute; left: 50%; top: 50%; display: grid; place-items: center; width: 39px; height: 39px; border: 1px solid var(--home-line); border-radius: 31%; background: var(--panel); color: var(--home-ink); box-shadow: inset 0 1px 0 #ffffff21, 0 8px 24px -12px var(--home-accent); pointer-events: auto; cursor: pointer; transition: box-shadow .2s, border-color .2s; }
.orbit-node :deep(svg), .orbit-node :deep(img) { width: 48%; height: auto; pointer-events: none; }
.orbit-node[aria-expanded="true"], .orbit-node:focus-visible { z-index: 3; border-color: var(--home-accent); box-shadow: 0 0 24px color-mix(in srgb, var(--home-accent) 24%, transparent); }
.orbit-name { position: absolute; top: calc(100% + 5px); font-size: 11px; font-weight: 600; white-space: nowrap; }
.orbit-info { position: absolute; top: calc(100% + 30px); left: 50%; transform: translateX(-50%); display: grid; width: max-content; max-width: min(220px, 54vw); padding: 12px 15px; gap: 5px; border: 1px solid var(--home-line); border-radius: 14px; text-align: left; color: var(--home-ink); background: var(--panel); box-shadow: 0 14px 34px -15px #0004; font: 13px/1.45 var(--mono); overflow-wrap: anywhere; pointer-events: none; }
.orbit-left .orbit-info { left: 0; transform: none; }
.orbit-right .orbit-info { left: auto; right: 0; transform: none; }
.orbit-bottom .orbit-info { top: auto; bottom: calc(100% + 10px); }
@media (min-width: 640px) {
  .model-orbit { padding-top: 112px; }
  .orbit-stage { height: 576px; }
  .orbit-node { width: 54px; height: 54px; }
  .orbit-name { font-size: 14px; }
}
@media (min-width: 1024px) {
  .model-orbit { padding-top: 0; }
  .orbit-intro { display: flex; align-items: center; min-height: 736px; text-align: left; }
  .orbit-intro > div { max-width: min(35vw, 448px); }
  .orbit-intro h2 span { display: block; }
  .orbit-intro .lead { max-width: min(30vw, 384px); margin-left: 0; text-wrap: pretty; }
  .orbit-stage { position: absolute; inset: 0; height: auto; background-position: center; background-image: radial-gradient(ellipse 42% 48% at 66.5% 50%, color-mix(in srgb, var(--home-accent) 12%, transparent), transparent); }
  .orbit-plane { left: 66.5%; width: min(57%, 890px); height: min(36vw, 460px); }
}

/* Model examples and dialogue */
.scene { overflow: clip; }
.scene::before { background: var(--home-accent); opacity: .16; }
.terminal { padding-block: 144px; }
.terminal::after { content: ''; position: absolute; inset: 0; background: linear-gradient(90deg, var(--home-canvas), transparent), linear-gradient(var(--home-canvas), transparent 24% 75%, var(--home-canvas)); z-index: -1; }
.split { display: grid; grid-template-columns: 1fr 1.15fr; align-items: center; gap: 48px; }
.split > * { min-width: 0; }
.split h2 span { display: block; }
.model-picks { display: grid; gap: 8px 16px; grid-template-columns: repeat(2, minmax(0, 1fr)); margin-top: 26px; }
.model-picks a { display: flex; align-items: center; gap: 10px; padding-block: 10px; border-bottom: 1px solid var(--home-line); font-size: 13px; overflow-wrap: anywhere; }
.model-picks a span { margin-left: auto; color: var(--home-muted); }
.model-picks a:hover, .model-picks a:hover span { color: var(--home-accent); }
.conversation { background: color-mix(in srgb, var(--panel) 92%, transparent); border: 1px solid var(--home-line); border-radius: 18px; box-shadow: var(--lift); font-size: 16px; line-height: 1.8; }
.conversation-bar { display: flex; align-items: center; justify-content: space-between; padding: 13px 28px; font-size: 13px; color: var(--home-muted); border-bottom: 1px solid var(--home-line); }
.messages { padding: 28px; overflow-wrap: anywhere; }
.messages .prompt, .question { width: fit-content; padding: 12px 17px; border-radius: 16px 16px 4px; font-weight: 500; }
.messages .prompt { margin: 0 0 18px auto; max-width: 88%; background: var(--tint); }
.conversation pre { margin-top: 24px; padding: 14px 16px; border: 1px solid var(--home-line); border-radius: 12px; font: 13px/24px var(--mono); background: var(--home-canvas); white-space: pre-wrap; overflow-wrap: anywhere; }
.conversation pre span, .conversation small { color: var(--home-accent); }
.caret { display: inline-block; width: 2px; height: 1em; margin-left: 4px; background: var(--home-accent); vertical-align: -.12em; animation: blink 1s steps(1) infinite; }
@keyframes blink { 50% { opacity: 0; } }
.stage { padding-block: 96px; }
.stage::before { background: linear-gradient(transparent, var(--home-accent) 22% 72%, transparent); }
.dialogue { display: grid; grid-template-columns: 2fr 3fr; margin-top: 40px; gap: 24px; align-items: start; }
.dialogue > * { min-width: 0; }
.question { background: #155aca; color: white; line-height: 1.85; margin-bottom: 20px; }
.dialogue .messages { padding: 20px; }
.dialogue small { display: block; font-weight: 600; margin-bottom: 6px; }
.dialogue code { display: inline-block; margin-top: 12px; font-size: 14px; }
.dialogue pre { margin-block: 12px; }

/* Rates and onboarding */
.rate-table { margin-top: 40px; border: 1px solid var(--home-line); background: var(--panel); padding: 8px 20px 12px; border-radius: 18px; box-shadow: var(--lift); }
.rate-caption { display: flex; justify-content: space-between; align-items: center; height: 48px; font-size: 14px; }
.rate-caption button { min-height: 40px; font-size: 13px; }
.rate-table > p { padding-block: 18px; color: var(--home-muted); }
.rate-table table { width: 100%; table-layout: fixed; border-collapse: collapse; font-size: 15px; font-variant-numeric: tabular-nums; }
.rate-table th, .rate-table td { text-align: right; border-top: 1px solid var(--home-line); padding: 14px 12px; overflow-wrap: anywhere; }
.rate-table th { font-weight: 500; }
.rate-table th:first-child { text-align: left; width: 48%; }
.rate-table th:nth-child(2) { width: 22%; }
.rate-table thead, .rate-item td:nth-child(2) { color: var(--home-muted); font-size: 14px; }
.rate-table .rate-item th { padding: 0; }
.rate-item { cursor: pointer; transition: background .18s; }
.rate-item:hover, .rate-item.selected { background: var(--tint); }
.rate-item button { display: flex; text-align: left; align-items: center; gap: 11px; width: 100%; padding: 18px 12px; overflow-wrap: anywhere; }
.rate-item button :deep(svg:last-child) { margin-left: auto; flex-shrink: 0; color: var(--home-muted); transition: transform .2s; }
.rate-item.selected button :deep(svg:last-child) { transform: rotate(180deg); }
.rate-item td:nth-child(3) { color: var(--home-accent); font-weight: 650; }
.model-list ul { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); text-align: left; gap: 14px 24px; padding-block: 5px; }
.model-list li { display: flex; align-items: center; gap: 8px; overflow-wrap: anywhere; font-size: 13px; }
.rate-actions { margin-top: 32px; }
.rate-actions .hero-btn { border-radius: 11px; padding-inline: 20px; }
.steps ol { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 32px; margin-top: 48px; }
.steps li { border-top: 2px solid var(--home-accent); padding-top: 18px; }
.steps strong { font: 600 36px/1.4 var(--mono); color: var(--home-accent); }
.steps h3 { margin: 10px 0; font-size: 20px; font-weight: 600; }
.steps p, .faq details p { color: var(--home-muted); line-height: 1.85; overflow-wrap: anywhere; }
.guides { gap: 24px; }
.guides a { min-height: 44px; font-size: 15px; font-weight: 500; }
.faq { max-width: 768px; }
.faq h2 { margin-bottom: 40px; }
.faq details { border-bottom: 1px solid var(--home-line); }
.faq details:first-of-type { border-top: 1px solid var(--home-line); }
.faq summary { display: flex; justify-content: space-between; align-items: center; gap: 24px; min-height: 80px; padding-block: 20px; font-size: 17px; font-weight: 500; list-style: none; }
.faq summary::-webkit-details-marker { display: none; }
.faq summary::after { content: '+'; font-size: 23px; font-weight: 400; transition: transform .25s; }
.faq [open] summary::after { transform: rotate(45deg); }
.faq summary:hover, .faq [open] summary { color: var(--home-accent); }
.faq details p { padding: 0 24px 24px 0; }
.faq > a { margin-top: 24px; min-height: 44px; }
.closing { text-align: center; padding-block: 32px 160px; }
.brand-home .closing h2 { max-width: 896px; margin-inline: auto; font-size: 60px; }
.closing .lead { margin-inline: auto; }
.closing .primary { margin-top: 36px; }
.home-footer { overflow: clip; background: linear-gradient(transparent 50%, var(--tint)); }
.footer-word { width: min(100%, 1152px); margin: 0 auto; padding-inline: 24px; text-align: center; font: 600 min(21.2vw, 245px)/.91 'Rain Archivo', 'Microsoft YaHei', sans-serif; letter-spacing: -.06em; color: color-mix(in srgb, var(--home-accent) 28%, transparent); white-space: nowrap; transform: translateY(.13em) skewX(-7deg); }
.home-footer { border-top: 1px solid var(--home-line); }
.footer-main { display: grid; grid-template-columns: minmax(0, 1.6fr) repeat(3, minmax(0, .7fr)); gap: 48px; padding-top: 64px; padding-bottom: 56px; }
.footer-brand p { margin: 18px 0 0; max-width: 300px; color: var(--home-muted); font-size: 13px; line-height: 1.8; }
.footer-col { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; }
.footer-col h3 { margin: 4px 0 14px; font-size: 12px; font-weight: 600; letter-spacing: .02em; }
.footer-col a { padding: 5px 0; color: var(--home-muted); font-size: 13px; transition: color 160ms; }
.footer-col a:hover { color: var(--home-ink); }
.footer-bottom { display: flex; justify-content: space-between; align-items: center; gap: 20px; min-height: 72px; border-top: 1px solid var(--home-line); color: var(--home-muted); font-size: 12px; }
.footer-bottom > div { display: flex; gap: 24px; }
.footer-bottom a { display: inline-block; padding: 10px 0; transition: color 160ms; }
.footer-bottom a:hover { color: var(--home-ink); }
.compact-home { display: flex; flex-direction: column; background: var(--home-soft); }
.compact-main { display: flex; flex: 1; align-items: center; justify-content: center; padding: 64px 24px; }
.compact-content { width: min(100%, 640px); text-align: center; animation: home-enter 500ms both; }
.compact-mark { width: 72px; height: 72px; margin: 0 auto 28px; object-fit: contain; border-radius: 20px; }
.compact-content h1 { font-size: clamp(38px, 7vw, 64px); font-weight: 600; letter-spacing: -.04em; line-height: 1.15; overflow-wrap: anywhere; }
.compact-content p { margin: 22px auto 32px; font-size: 17px; color: var(--home-muted); line-height: 1.8; white-space: pre-wrap; overflow-wrap: anywhere; }
.compact-footer { padding: 24px; border-top: 1px solid var(--home-line); text-align: center; font-size: 12px; color: var(--home-muted); overflow-wrap: anywhere; }
@keyframes home-enter { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: translateY(0); } }
@keyframes emblem-draw { from { stroke-dashoffset: 470; } to { stroke-dashoffset: 0; } }
@keyframes brand-breathe { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-2px); } }
@keyframes brand-sheen { 0%, 12% { background-position: 150% 0; opacity: 0; } 28% { opacity: 1; } 48%, 100% { background-position: -50% 0; opacity: 0; } }
@keyframes emblem-orbit { to { transform: rotate(360deg); } }
@keyframes emblem-signal { 0%, 70%, 100% { opacity: 0; transform: scale(.65); } 15% { opacity: .65; } 55% { opacity: 0; transform: scale(1.65); } }

@media (prefers-reduced-motion: no-preference) {
  @supports (animation-timeline: view()) {
    .brand-home:not(.motion-paused) :is(h2, .lead, .bento-grid article, .steps li) {
      animation: emerge linear both;
      animation-timeline: view();
      animation-range: entry 12px entry 210px;
    }
    @keyframes emerge { from { opacity: 0; translate: 0 40px; } }
  }
}
.motion-paused *, .motion-paused *::before, .motion-paused *::after { animation-play-state: paused !important; }
.motion-paused .sample-card { transform: none; }
.motion-paused .hero-intro h1 span { animation: none; }
@media (max-width: 1023px) {
  .nav-links { gap: 14px; }
  .home-nav { padding-inline: 10px; gap: 14px; }
  .sign-in { margin-inline: 6px; }
  .split, .dialogue { grid-template-columns: minmax(0, 1fr); }
  .split h2 span { display: inline; }
  .model-picks { max-width: 640px; }
  .dialogue { gap: 20px; }
  .model-list ul { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 900px) {
  .mobile-menu { display: flex; }
  .nav-links, .sign-in { display: none; }
  .footer-main { gap: 25px; }
}
@media (max-width: 767px) {
  .home-nav { gap: 6px; }
  .home-nav-console { padding-inline: 10px; }
  .steps ol { grid-template-columns: 1fr; gap: 40px; }
  .hero-intro h1 span { display: block; }
  .footer-main { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 32px; padding-block: 48px; }
  .footer-brand { grid-column: 1 / -1; }
  .footer-bottom { flex-direction: column; align-items: flex-start; gap: 0; padding-block: 16px; }
}
@media (max-width: 639px) {
  .wrap { padding-inline: 16px; }
  .block { padding-block: 80px; }
  .brand-home h2 { font-size: clamp(24px, 7.65vw, 30px); }
  .brand-home .closing h2 { font-size: 36px; }
  .closing { padding-bottom: 112px; }
  .home-header { padding-inline: 8px; }
  .home-nav { padding-inline: 5px; }
  .home-brand { gap: 6px; font-size: 16px; }
  .home-brand-mark { width: 26px; height: 26px; }
  .home-nav-actions { gap: 0; }
  .home-nav-actions :deep(.relative > button) { padding-inline: 4px; }
  .home-user-initial, .brand-home:not(.compact-home) .home-nav-console { display: none; }
  .hero-intro h1 { font-size: clamp(29px, 9.23vw, 36px); line-height: 1.4; }
  .hero-description { font-size: clamp(15px, 4.4vw, 18px); }
  .hero-actions { flex-direction: column; margin-top: 28px; }
  .hero-actions .hero-btn { width: 100%; }
  .sample-frame { margin-top: 48px; }
  .sample-card pre { font-size: 13px; line-height: 28px; }
  .sample-bar { gap: 2px; padding-inline: 9px; }
  .sample-bar button { font-size: 13px; padding-inline: clamp(4px, 2vw, 10px); }
  .sample-line { padding-inline: 18px; }
  .terminal { padding-block: 96px; }
  .stage { padding-block: 64px; }
  .messages, .dialogue .messages { padding: 18px; }
  .conversation-bar { padding-inline: 18px; }
  .conversation { font-size: 15px; }
  .model-picks { grid-template-columns: 1fr; gap: 2px; }
  .rate-table { padding: 6px 10px 10px; }
  .rate-table table, .rate-table thead { font-size: 13px; }
  .rate-table th, .rate-table td { padding: 14px 4px; }
  .rate-table th:first-child { width: 62%; }
  .rate-table th:nth-child(2), .rate-item td:nth-child(2) { display: none; }
  .rate-item button { padding: 15px 4px; gap: 7px; }
  .model-list ul { grid-template-columns: 1fr; padding: 2px 5px; }
  .rate-actions .hero-btn { padding-inline: 15px; font-size: 14px; }
  .guides { gap: 8px 14px; }
  .guides a { font-size: 13px; }
  .faq summary { font-size: 16px; }
  .footer-word { padding: 0; }
}
@media (max-width: 369px) {
  .sample-bar .copy-snippet span { position: absolute; clip-path: inset(50%); }
  .sample-bar .copy-snippet { min-width: 30px; }
  .home-icon-link { width: 30px; }
  .home-brand { font-size: 14px; }
}
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation: none !important; transition: none !important; }
  .home-motion-toggle, .home-brand-symbol::after, .emblem-node-ring { display: none; }
  .sample-card { transform: none; }
}

/* Inline subsets of the reference page’s Latin typefaces, scoped to the home view.
Copyright 2024 The Geist Project Authors (https://github.com/vercel/geist-font)
Copyright 2020 The Archivo Project Authors (https://github.com/Omnibus-Type/Archivo)

This Font Software is licensed under the SIL Open Font License, Version 1.1.
This license is copied below, and is also available with a FAQ at:
https://scripts.sil.org/OFL


-----------------------------------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
-----------------------------------------------------------

PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide
development of collaborative font projects, to support the font creation
efforts of academic and linguistic communities, and to provide a free and
open framework in which fonts may be shared and improved in partnership
with others.

The OFL allows the licensed fonts to be used, studied, modified and
redistributed freely as long as they are not sold by themselves. The
fonts, including any derivative works, can be bundled, embedded,
redistributed and/or sold with any software provided that any reserved
names are not used by derivative works. The fonts and derivatives,
however, cannot be released under any other type of license. The
requirement for fonts to remain under this license does not apply
to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright
Holder(s) under this license and clearly marked as such. This may
include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the
copyright statement(s).

"Original Version" refers to the collection of Font Software components as
distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting,
or substituting -- in part or in whole -- any of the components of the
Original Version, by changing formats or by porting the Font Software to a
new environment.

"Author" refers to any designer, engineer, programmer, technical
writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining
a copy of the Font Software, to use, study, copy, merge, embed, modify,
redistribute, and sell modified and unmodified copies of the Font
Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components,
in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled,
redistributed and/or sold with any software, provided that each copy
contains the above copyright notice and this license. These can be
included either as stand-alone text files, human-readable headers or
in the appropriate machine-readable metadata fields within text or
binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font
Name(s) unless explicit written permission is granted by the corresponding
Copyright Holder. This restriction only applies to the primary font name as
presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font
Software shall not be used to promote, endorse or advertise any
Modified Version, except to acknowledge the contribution(s) of the
Copyright Holder(s) and the Author(s) or with their explicit written
permission.

5) The Font Software, modified or unmodified, in part or in whole,
must be distributed entirely under this license, and must not be
distributed under any other license. The requirement for fonts to
remain under this license does not apply to any document created
using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are
not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE
COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.
*/
@font-face { font-family: "Rain Archivo"; font-weight: 600; font-display: swap; src: url(data:font/woff2;base64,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) format("woff2"); }
@font-face { font-family: "Rain Geist"; font-weight: 100 900; font-display: swap; src: url(data:font/woff2;base64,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) format("woff2"); }
@font-face { font-family: "Rain Mono"; font-weight: 100 900; font-display: swap; src: url(data:font/woff2;base64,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) format("woff2"); }
.sky::before { mask-image: url(data:image/webp;base64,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); }
.terminal::before { mask-image: url(data:image/webp;base64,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); }
.stage::before { mask-image: url(data:image/webp;base64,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); }

</style>
