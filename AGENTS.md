# AGENTS.md — sshzy 统一仓库 工作规范

> 本文件约束所有在本仓库（中转站运营 / sshzy）中的操作。每次动工前先读一遍。目标：让 agent 明确「仓库里有什么、怎么构建、怎么部署、能干什么、绝不能干什么」。

---

## 0.1 Agent 修改与发布测试约定

- 用户提出功能、修复或调整点时，固定流程为：修改源码 → 本地 commit → 重建并重启本地服务 → 提供本地访问地址。
- 本地服务必须反映最新一次提交，不能只重建后端或只重启容器而遗漏前端静态产物。涉及 `frontend/`、共享前端资源或 i18n 时，必须依次执行前端生产构建、在线等价产物生成、`ui/current` 装配和入口资源完整性检查；涉及 `image-playground/` 或 `docs/` 时，也必须同步其构建/装配产物。完成后再重启受影响容器并检查 `http://127.0.0.1:8080/health`。
- 每次修改结束前必须给用户一个可直接打开或刷新的本地 URL，让用户立即查看本次效果。页面仍显示旧版本时，先核对 `ui/current/index.html` 的入口资源与源码产物，不能把“未装配前端”误报为已完成。
- 开发和本地重启阶段不运行单元测试、集成测试、E2E、lint 或测试套件；只为重启本地而执行必要的前后端构建。
- 测试文件可以随功能修改一起编辑和提交，但在用户明确要求“发布”或“部署”前不执行。
- 只有用户明确说“发布”“部署”或“上线”时，才进入发布流程；发布前按本次改动分类执行对应验证，全部通过后才允许 push、构建发布物或部署。
- 发布前的最小分类验证矩阵：
  - `backend/`、Go API、数据库、迁移：对应 Go package 测试、必要的 migration/集成测试，以及后端编译。
  - `frontend/`、Vue 页面、i18n、交互：前端 typecheck、相关 Vitest、生产构建和必要的浏览器验收。
  - `image-playground/`：对应测试、类型检查和生产构建。
  - 发布脚本、updater、签名、版本号：release/updater 单测、静态检查、干净构建和发布门禁。
  - 安全审计、权限、支付、计费等高敏感逻辑：除常规测试外，发布前补充对应回归或真实链路验证。
- 如果用户只要求修改而未要求发布，不得自行 push、创建 Release、部署生产或触发长期运行的发布/监控任务。
- 用户明确要求发布时，应报告实际执行的测试类别、结果以及未覆盖项；不得把“未测试”描述为“已验证”。

---

## 0. 统一仓库结构

本仓库把所有来源（sub2api 主仓库、sshzyu 前端 fork、sshzyu-docs、gpt_image_playground）整理为一个统一的 sshzy 仓库。**所有路径以下列相对路径为准，禁止引用已合并的旧路径。**


| 路径                        | 内容                                                                  | 角色                       |
| ------------------------- | ------------------------------------------------------------------- | ------------------------ |
| `frontend/`               | Vue 前端源码（`sub2api-frontend`）                                        | 品牌 UI 源码，`pnpm build` 产出 |
| `backend/`                | Go 后端源码（+ `backend/Dockerfile` 纯后端构建）                               | 服务端源码                    |
| `Dockerfile`              | 仓库根多阶段 Dockerfile（前端 build → Go 编译 embed → 运行时）                     | 本地后端镜像构建                 |
| `docker-compose.yml`      | 本地统一栈编排（sshzyu-ui + sub2api + postgres + redis）                     | 本地一键启动                   |
| `nginx/`                  | 本地 nginx 配置（`default.conf` 等，与线上同构、无 TLS）                           | 本地站点入口                   |
| `ui/`                     | UI 构建产物装配（`current/` + `shared/` + `releases/`）；`current/`、`shared/` 已忽略，不入版本库 | 站点静态资源，nginx 直读          |
| `docs/`                   | **线上文档站**（前端 nginx 挂到 `/docs/`）                                     | 对外公开                     |
| `image-playground/`       | 生图工作台源码（React + TS + Vite，`npm run build` 产出 `dist`）                | 生图工作台源码（唯一源）              |
| `playground/`             | 生图工作台构建产物（由 `image-playground/` 生成，nginx 挂到 `/image/`）            | 生图工作台产物，nginx 直读         |
| `sshzyu-media-skills/`    | SSHZYU 媒体技能套件根（具名发行仓库）；可安装技能并列在 `sshzyu-media-skills/skills/<名称>/`（不含真实 `.env`） | 套件打包与安装源 |
| `scripts/`                | `rebuild.sh` + 构建/校验脚本                                              | 本地重建                     |
| `scripts/release/`        | 发布准入、migration 审阅记录                                                 | GitHub 发布辅助              |
| `backend/pkg/release/`    | 共享发布契约、版本比较和验签                                                      | 后端/执行器共用                 |
| `backend/pkg/deployment/` | 维护屏障、在途计数                                                           | 更新期间业务保护                 |
| `tools/sshzy-updater/`    | 独立 Go module、宿主机执行器及发布 CLI                                          | 不在网站进程内运行                |
| `deploy/updater/`         | 执行器配置、unit、挂载样例和手册                                                  | 样例，不代表已接入生产              |
| `.github/workflows/`      | 验证与定制发布工作流                                                          | 不自动上线                    |
| `deploy/`                 | 本地运行时数据卷（`data/`、`postgres_data/`、`redis_data/`，已被 `.gitignore` 忽略） | 本地数据                     |
| `records/`                | 运营问答梳理记录（`.gitignore` 忽略，不入版本库、不对外）                                 | 内部记录                     |
| `plan_docs/`              | 本地规划/方案文档（`.gitignore` 忽略，不入版本库、仅本地保留、不对外）                           | 本地规划文档                   |


**构建链**：
- UI：`frontend/`(源码) → `scripts/rebuild.sh` → `ui/current`、`ui/shared`（静态产物）
- Git 只管理 UI 源码与构建脚本，不管理 `ui/current`、`ui/shared`；首次检出后运行本地重建生成静态目录。忽略或取消跟踪不删除本地资源，也不清理历史 release。
- 生图工作台：`image-playground/`(源码) → `scripts/build-playground.sh` → `playground/`（静态产物）

---

## 1. 服务器与 SSH

本工作区只服务一台服务器：**us-server**。其地址、hostname 与连接凭据由各人本机 SSH 配置维护，本文件不写死。

- **SSH 连接：使用你本地的 SSH 配置**。本仓库为多人协作，主机别名（`us-server`）、密钥等连接凭据由各人按自己本机 `~/.ssh/config` 维护，本文件不写死具体的密钥路径或本机专属配置。
- 服务器上**没有源码、没有 git 仓库**，sub2api 使用本地构建镜像 + `docker save/load` 部署。
- **定制发布主链已源码化**：本地开发 → GitHub 检查/构建 → GHCR 镜像与签名 Release → 网站人工准备/确认。生产仍需按 `deploy/updater/README.md` 完成一次性接入；接入前继续使用人工发布，不把代码改造当成服务已启用。
- **所有上传统一使用 rsync，不使用 scp**，目标主机使用 `us-server` 别名。目录上传使用 `-a --partial --info=progress2`；镜像归档使用 `--partial --append-verify --info=progress2`，完成后核对本地与服务器 SHA256。`.tar.gz` 已压缩，不再加 `-z`；不得使用 `--delete` 删除远端历史资源、日志或备份。
- **Windows 传输**：本机未安装原生 rsync 时，使用 WSL Ubuntu 的 rsync；Windows 文件路径转换为 `/mnt/<盘符>/...`。SSH 必须复用已有本机配置，可通过 rsync 的 `-e` 指定 Git for Windows 的 `ssh.exe`；不要为传输复制私钥到仓库或放宽凭证文件权限。

> ❌ **边界声明**：其它任何服务器（尤其 `Ravi-server` `199.68.217.212`）不在本工作区职责范围，不对其做任何操作。

---

## 2. 线上服务拓扑（us-server）

```
sshzyu.com / www.sshzyu.com (443, Certbot 管理)
  ├─ /          → /opt/sshzyu-ui/current/  静态 UI（SPA 路由）
  ├─ /assets/   → /opt/sshzyu-ui/shared/assets/  共享资源（防白屏）
  ├─ /docs/     → /opt/sshzyu-docs/        文档站
  ├─ /image/    → /opt/imageplayground/    生图工作台
  └─ /api /v1 /health /models 等 → proxy_pass http://127.0.0.1:8080 (sub2api 容器)
```

### 2.1 sub2api 后端（Docker Compose，`/opt/sub2api-deploy/docker-compose.yml`）


| 容器                 | 镜像                                                                                     | 端口                    | 说明                    |
| ------------------ | -------------------------------------------------------------------------------------- | --------------------- | --------------------- |
| `sub2api`          | 人工部署 `local/sub2api-batch:<tag>`；接入后 `ghcr.io/ravicc02/sshzyu-backend@sha256:<digest>` | `127.0.0.1:8080→8080` | 主应用，**纯 Go 后端，不内嵌前端** |
| `sub2api-postgres` | `postgres:18-alpine`                                                                   | 内网 5432               | 数据库                   |
| `sub2api-redis`    | `redis:8-alpine`                                                                       | 内网 6379               | 缓存                    |


- **⚠️ 区分部署模式**：`local/` 人工镜像不能从 registry pull，继续用 save/load；接入后的定制版从自己的 GHCR 按签名清单 digest 拉取，禁止使用官方镜像或浮动 `latest` 替换定制版。源码工作流存在不等于镜像已经发布。
- `.env`（`/opt/sub2api-deploy/.env`）：数据库/Redis/JWT/账号等敏感凭证，**含值不外传**，只用路径引用。
- `data/`（挂载 `/app/data`）：`config.yaml`、日志、插件、页面；`backups/` 等历史备份**不要删**
- 健康检查：`curl http://127.0.0.1:8080/health` → `{"status":"ok"}`

### 2.2 sshzyu-ui（品牌前端，nginx 直出静态文件）

- 部署目录：`/opt/sshzyu-ui/`
  - `releases/<版本>/`：历史版本（回退保障，**不要清理**）
  - `current`：软链指向当前生效 release
  - `shared/assets/`：跨版本累积资产（nginx `/assets/` 指向这里）
  - `switch-release.sh`：切版本（改 `current` 软链 + nginx reload），**不要手动** `ln`
- **改线上 UI = 走本地构建 → 上传新 release 目录 → 切 current**（见第 5 节）。

### 2.3 关键 nginx 文件（改前先看全，结构复杂）

- `/etc/nginx/sites-enabled/sub2api`：站点主配置（UI 静态 + API 反代 + SPA 路由 + 防白屏守卫）
- `/etc/nginx/snippets/sub2api-proxy.conf`：反代参数
- `/etc/nginx/snippets/sshzyu-ui/`：UI 版本 patch 配置
- `/etc/nginx/conf.d/00-sub2api-map.conf`、`20-sshzyu-ui-map.conf`：map 定义
- **改 nginx 配置必须**：备份 → `nginx -t` → `nginx -s reload`（**不 restart**）。

---

## 3. 端到端开发部署流程

### 3.0 定制版日常发布主链（完成首次接入后）

1. 保留官方基线与本地定制的三方整合规则；每次发布递增 `backend/cmd/server/VERSION` 的 `rN` 并同步 `upstream-baseline.json`，不得复用旧版本。定制 tag 前缀为 `sshzy-v`，不用官方 `vX.Y.Z`。
2. 本地定向验证和 pre-push 守卫通过后，按用户授权提交/推送；不得擅自提交未归属的改动。GitHub 对 main 执行全量门禁，成功且版号递增才发布；失败阻断，不能伪造通过。
3. `.github/workflows/publish-custom.yml` 只发布签名 manifest、同提交 UI、精简后端镜像和执行器产物，不持生产 SSH 私钥，不重启站点。
4. 网站只更新 `ravicc02/sshzyu` / `ghcr.io/ravicc02/sshzyu-backend` 的签名定制版。官方 `Wei-Shaw/sub2api` 仅用于基线核验与提醒，不提供本站安装/回退按钮。
5. 准备阶段只下载、验签和预检；激活需要真人管理员、近期 TOTP、明确 migration 列表与停机确认。未配置执行器/信任链/权限时禁止回退旧的原地二进制更新逻辑。
6. 独立宿主机执行器通过 Unix socket 控制，不暴露公网、不挂 Docker socket 给网站。首次安装、凭证配置、权限、服务启停及生产迁移均需单独授权。
7. 首版维护窗口包含优雅退出和离线数据库备份，不能保证几秒完成。失败保留记录/备份，不自动还原数据库；人工恢复见 `deploy/updater/README.md`。

下述 3.1–3.3 保留为首次接入、人工应急和离线发布方式；上传继续只用 rsync。

### 3.1 修改前端 → 本地验证 → 线上发布（UI）

```bash
# 1. 改源码：frontend/src/ ...
cd /f/中转站运营/sshzy

# 2. 本地重建站点（install → build → fw-cachebust → 装配到 ui/）
bash scripts/rebuild.sh

# 3. 本地浏览器验证（确认 UI / image / docs 正常）
#    http://127.0.0.1:8080/

# 4. 提交源码（正源是 frontend/，构建链自动产出 ui/）
git add -A && git commit

# 5. 上传到新 release（将 <new> 替换为本次发布版本，不覆盖 current）
RELEASE="<new>"
ssh us-server "mkdir -p '/opt/sshzyu-ui/releases/$RELEASE'"
rsync -a --partial --info=progress2 ui/current/ "us-server:/opt/sshzyu-ui/releases/$RELEASE/"
```

> 上传与生效分开：校验新 release 后，按已授权的发布流程运行 `bash /opt/sshzyu-ui/switch-release.sh <new>` 切 `current`，保留旧 release 用于回退。固定 `shared/assets/fw-cachebust.js` 的更新与备份仍须按发布流程处理，不能因上传而提前切换。 前端产物 `ui/` 由构建生成，**不要手改**；只改 `frontend/` 源码再重建。

### 3.2 修改文档站（docs/）

`docs/` 是 VitePress 源码（6 组 24 页）；线上 nginx 读取构建产物，`scripts/docs-release.py` 发布时先构建再暂存 `docs/.vitepress/dist/`。直接拷贝源码上线会继续 serving 旧静态页。
线上目录为 `/opt/sshzyu-docs/`。主站 UI、后端与文档分别发布。
**升级主站版本不会同步文档。** 完整流程见 `deploy/docs/README.md`。

- 修改正文时，同步导航、分类页、图片和下载链接；新增文件必须纳入 Git。
- 发布范围是 Git 跟踪的完整 `docs/`，包含 `image/`、`vedio/`、`iamge/`、`install/`、样式和其他文档。不得只上传首页和正文。
- 本地预览直接使用 Compose 的 `docs/` 挂载。仅改独立文档无需重建后端或主站 UI；重启受影响的本地服务并检查 `/health`。`docs/legal/` 被主站前端在构建时读取，修改它时仍须重建并装配主站 UI。
- 只有用户授权发布或部署后，才执行下面的发布检查和线上同步。

```bash
python -m unittest discover -s scripts/tests -p test_docs_release.py -v
python scripts/docs-release.py check
# 完成本地提交后再部署；脚本拒绝未提交的 docs/ 修改。
python scripts/docs-release.py deploy
```

脚本固定连接 `us-server`。流程为完整暂存、检查链接、rsync 上传、SHA256 校验、完整备份、资源及子页面同步、首页原子替换，再做逐文件公网验收。
Windows 缺少原生 rsync 时，使用 WSL Ubuntu 的 rsync，并复用 Windows 本机 SSH 配置。
脚本不使用 `--delete`，保留所有历史资源和备份；不重启生产 nginx 或后端。

**主站上线的文档门槛**：比较服务器 `/opt/sshzyu-docs-deployed.json` 的 `docs_tree` 与 `git rev-parse HEAD:docs`。不一致或没有部署记录时，文档为待发布状态。
同次授权的站点部署包含文档改动时，须一并发布文档；授权范围不含文档时，明确报告“文档待发布”。
验收分别报告主站、文档、生图工作台状态，不得用主站版本号或健康检查代替文档验收。

发布后必须确认 `/docs/`、`/docs/image/`、`/docs/vedio/`、动态正文及引用资源正常，并对全部发布文件做公网 SHA256 比对。
GitHub `verify.yml` 的 `docs` job 只执行校验，不连接或部署生产服务器。

### 3.3 修改后端 → 构建镜像 → 线上部署

后端是纯 Go，**改源码后必须重建镜像**并重新部署。

```bash
# 1.（可选）更新后端版本号（决定二进制内嵌的 --version / UI 版本标签）
#    backend/cmd/server/VERSION 是完整本地构建号（X.Y.Z-rN）。
#    必须与仓库根 upstream-baseline.json 的 local_build_version 一致。

# 2. 正式发布镜像（线上纯后端，须显式注入构建版本和提交 SHA）
VERSION="$(tr -d '\r\n' < backend/cmd/server/VERSION)"
COMMIT="$(git rev-parse HEAD)"
DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
python scripts/upstream_release_guard.py --validate-clean-build --build-target backend
(cd backend && docker build --build-arg VERSION="$VERSION" --build-arg COMMIT="$COMMIT" --build-arg DATE="$DATE" -t "local/sub2api-batch:$VERSION" .)

# 3. 本地验证版本和 Git SHA
# docker run --rm "local/sub2api-batch:$VERSION" /app/main --version
# 输出必须含完整本地版本号及预期提交 SHA；推送/部署之前还须核对业务测试和线上变更流程。

# 4. 导出镜像 tar（若服务器无法直接访问本地 Docker）
docker save local/sub2api-batch:<tag> | gzip -6 > /tmp/sub2api-<tag>.tar.gz

# 5. 上传（统一使用 rsync，连接方式按本机 SSH 配置）
rsync --partial --append-verify --info=progress2 "/tmp/sub2api-<tag>.tar.gz" us-server:/tmp/
# 核对本地与远端归档 SHA256 一致后，才继续加载和部署

# 6. 服务器：加载镜像 + 更新 compose tag + 重建容器
ssh us-server '
docker load -i /tmp/sub2api-<tag>.tar.gz
sed -i "s|local/sub2api-batch:[^ ]*|local/sub2api-batch:<tag>|g" /opt/sub2api-deploy/docker-compose.yml
cd /opt/sub2api-deploy && docker compose up -d --no-build --force-recreate sub2api
'

# 7. 验证
ssh us-server 'docker exec sub2api /app/main --version && curl -s http://127.0.0.1:8080/health'
```

> **版本号规则**：本地定制版完整版本号由 `backend/cmd/server/VERSION` 决定，格式为 `X.Y.Z-rN`；`resolve-version.sh` 不再从本地/官方 tag 自动推断。`upstream-baseline.json` 必须与版本文件及官方稳定 Release/tag/commit 对齐。根 Dockerfile 默认构建本地 `source` 内嵌前端镜像；发布根镜像需先运行 `python scripts/upstream_release_guard.py --validate-clean-build --build-target root`，然后以 `--build-arg BUILD_TYPE=release` 及 VERSION、COMMIT、DATE 显式构建。`backend/Dockerfile` 只构建线上纯后端 `release` 镜像，发布前应使用 `--build-target backend` 验证。正式发布须核验镜像 tag、二进制输出及管理端 `build_type`。 **推送门禁**：每次向 `origin` 推送前运行 `python scripts/upstream_release_guard.py`，在当前机器执行一次 `git config core.hooksPath .githooks` 启用自动 `pre-push`。守卫读取待推送提交中的基线、核对官方最新稳定 Release 及 tag SHA；上游状态未知或有新版本时阻止 push 并向用户汇报，未经确认不得自动合并。钩子是本机机制，可被跳过；团队级强制保护已由服务端 `main` 分支保护承接（见 §3.4）。完整三方增量合并、migration 和部署边界见本地规划文档 `plan_docs/2026-10-06/official-upstream-versioning-workflow.md`（`plan_docs/` 不入版本库，仅本地保留）。 **回滚**：compose 改回旧 tag → `docker compose up -d --force-recreate`。 **定制更新回滚**：接入后的回滚使用已部署 history 中的签名版本，恢复后端、UI 和固定 bootstrap；必须先核对当前 schema 的兼容性。不能用容器内 `.backup`、官方 install.sh 或官方 Docker Hub 镜像替换定制版。

### 3.4 多人协作与提交规范

本仓库多人 + agent 协作。**按角色区分流程**：维护者直推、协作者走 PR、发版权归维护者。

**角色与权限**

| 角色 | 账号 | 权限 | 能否直推 `main` |
|---|---|---|---|
| 维护者 | `ravicc02` | admin | ✅ 可以（`enforce_admins=false`，可绕过分支保护） |
| 协作者 | `Eternite-0` | write | ❌ 不可以（`main` 要求 PR，write 推不了保护分支） |

**A. 维护者（`ravicc02`）—— 不走 PR，直接合入 `main`**

1. 本地改 → 本地验证 → `git push origin main`。不建分支、不开 PR。
2. **代价（必知）**：`push` 事件**不检查 required status check**，`verify` 是**事后**在后台跑、不阻塞你。所以**推送前先本地跑最小相关验证**——坏代码一旦进了 `main`，`verify` 再红也已经写在主干上了。
3. 不改 `VERSION` 的推送：`verify` 照跑，`publish` 空转，**不会误发**。

**B. 协作者（`Eternite-0`）—— 必须提 PR，由维护者审核合并**

1. 建分支（`feat/` `fix/` `docs/` `chore/` `build/`）→ push → 开 PR。
2. `verify.yml` 四个 job（`backend` / `frontend` / `image-playground` / `skills`）全绿才可合并；`skills` 首次成功运行后再加入服务端必需检查。
3. **审核是「约定」，不是「硬拦截」**：当前 `required_approving_review_count=0`，协作者技术上能自己点 Merge。**团队约定：协作者的 PR 由维护者审核后合并，协作者不要自行 Merge。** 若日后要改成硬拦截，把该值改为 `1` 即可——维护者不走 PR，不受影响。
4. **协作者的 PR 不得修改 `backend/cmd/server/VERSION`**（见下「发布」）。

**发布：唯一入口是 `VERSION`，且只有维护者能改**

1. `backend/cmd/server/VERSION` 递增 `rN` **并同步 `upstream-baseline.json`**，是唯一发版入口。
2. 只有版本严格递增，`publish-custom.yml` 才真正发布；未递增则 `verify` 跑完后 `publish` 自动跳过（不会误发）。
3. **`VERSION` 的修改权归维护者**：协作者若在 PR 里改了 `VERSION`，合并即误发 → 维护者 review 时必须逐行检查此文件。
4. **递增 `VERSION` ≠ 部署上线**：`publish` 只做构建 + 签名 + `gh release create` 传产物，站点切换**始终是人工操作**（管理员控制台 + 近期 TOTP，或宿主机受控 CLI）。**不要把「递增版本 / 合并 PR」误当成「部署上线」**。
5. 同一时刻只由一人递增版本；先 `git fetch origin && git pull --rebase origin main` 再递增，避免 `main` 分叉。

**分支保护配置须知（改配置前必读）**

- 必需检查的 context 必须写 `verify.yml` 的 **job 名**（`backend` / `frontend` / `image-playground` / `skills`），**不要**写成 `verify / backend` 这种「workflow 名 / job 名」形式——写错会让 required check 永远停在 expected 未满足状态，导致所有 PR 永久 `BLOCKED`（症状：CI 全绿却始终无法合并）。
- **新增 job 必须先成功运行过一次**，才能加入 required checks，否则同样会卡死所有 PR。
- `strict=false`：不要求 PR 基于最新 `main`，`main` 前进后无需再 rebase。
- 禁止 force-push `main`、禁止删除 `main`。

**通用规则**

- 提交信息用 conventional commits：`feat(scope): …` / `fix(scope): …` / `docs: …` / `chore: …`，一次提交只做一件事。
- 每台机器执行一次 `git config core.hooksPath .githooks` 启用 pre-push 守卫（核对官方上游 Release 状态）；钩子是本机机制、可被跳过，团队级强制由服务端 `main` 分支保护承接。
- 禁止：force-push 已发布分支、复用已发布的版本号、用官方镜像替换定制版、**协作者直推 `main`**。

> 详细三方合并、migration 安全与发布边界见本地规划文档 `plan_docs/2026-10-06/official-upstream-versioning-workflow.md`（`plan_docs/` 不入版本库，仅本地保留）。

### 3.5 定制更新与磁盘运维要点

> 首次接入后定制更新由宿主机执行器 `sshzy-updater` 驱动。以下要点均已源码核验，供日常运维与排障。

**更新门控（**`/etc/sshzy-updater/config.json`**）**

- 两个部署策略开关默认 `false`，**网页不提供修改入口**，只能以 root 编辑该文件：
  - `activation_enabled`：是否启用"网站定制更新入口"（决定后端 `CanUpdate`）。
  - `payment_callbacks_reviewed`：支付回调是否已复核。**本站确有支付业务**，开启前须确认支付回调具备重试与本地幂等，不得仅为解锁而翻转。
- **改后必须** `systemctl restart sshzy-updater`：daemon 在启动时读取并缓存该配置，不重启不生效。
- **门是设计内的，不是故障**：`payment_callbacks_reviewed=false` 时 activate 直接返回 `PAYMENT_CALLBACK_REVIEW_REQUIRED`。此时应如实告知"更新器有效开关仍关闭"，不得绕过。
- **两条激活路径的门不同**：网站控制台路径需真人管理员 + 近期 TOTP（step-up；TOTP 服务不可用会返回 `503 STEP_UP_UNAVAILABLE`）；宿主机 socket 路径（root + control token）不经过控制台 TOTP。二者勿混淆。
- **该标记无审计、无时效**：纯布尔，无"谁在何时复核"的记录；翻转前后建议补一次真复核。

**维护屏障与监控盲区**

- `maintenance.json` 属组必须是执行器的 `socket_gid`（容器内 `app` 的 gid，通常 1000）。属组错误会让后端读不到 → `DeploymentMaintenance` **fail-closed 全站 503**。
- `/health` **是放行路径**，维护态下仍返回 200——"健康检查全绿、业务 API 全 503"会静默发生。**必须另加一条对业务端点（如** `/v1/...`**）的外部拨测**。

**磁盘运维（发布前先看** `/` **使用率）**

- activate 的 backup 环节会写 `pg_dump -Fc`（未压缩，可能数百 MB）。空间紧张时先清理再发布。
- **可清理（非红线）**：`/tmp` 的旧镜像 tar 与脚本残留、`/var/cache/apt`（`apt-get clean`）、悬空镜像（`docker image prune -f`）、确认无用的历史 fat 镜像。
- **绝不能清（红线，见 §5）**：`backups/`、`ui/releases/`、`data/`、`*.bak*`，以及**当前与上一版的回滚镜像**（`local/sub2api-batch:<上一版>`、`ghcr…@<上一版 digest>`）。
- **不要用** `docker image prune -a`：会连同回滚镜像一起删除；必须按 ID 定向 `docker rmi`。
- 上传用的镜像 tar 部署后即从 `/tmp` 清掉，避免堆积（曾累积到 2.7G）。

---

## 4. 本地开发栈

本地 `docker-compose.yml` 一键启动（**与线上无关**，端口语义不同）。


| 端口               | 容器                                           | 角色                                          |
| ---------------- | -------------------------------------------- | ------------------------------------------- |
| `127.0.0.1:8080` | `sshzyu-ui-local`（nginx）                     | 本地站点唯一入口：UI + `/docs/` + `/image/` + API 反代 |
| `127.0.0.1:8081` | `sub2api-dev`（`local/sshzyu:dev`）            | 后端，仅本机可见                                    |
| 无外部端口            | `sub2api-postgres-dev` / `sub2api-redis-dev` | 数据库 / 缓存                                    |


```bash
# 启动（首次或改镜像后）
cp .env.example .env && docker compose up -d --build

# 日常：前端改动直接用 rebuild.sh，nginx bind-mount 直读，刷新即可
bash scripts/rebuild.sh

# 健康检查
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/health
```

- **⚠️ 本地** `8080` **= 站点 nginx；线上** `8080` **= sub2api 容器**。端口语义务必区分。
- `rebuild.sh` 是纯本地构建（`install → build → fw-cachebust → 装配`），**无** `git reset --hard` **风险**，可放心跑。

---

## 5. 能力边界

### ✅ 可以做

- 所有只读检查：`docker compose ps`、`docker logs`、`curl /health`、`cat` 配置（脱敏后）。
- 管理 sub2api 与 sshzyu-ui：重启容器、看日志、切 UI release。
- 备份数据目录。

### ❌ 绝对不能做（除非用户逐项明确授权）

- **改回 SSH 密码登录**：us-server 已禁密码、仅公钥（`PasswordAuthentication no`）。不得恢复、不得动 `sshd_config` 及 hardening 文件、不重复追加 authorized_keys。
- **改核心网络/SSH 配置前**：先备份 → 校验语法 → 留有另一条登录途径，避免锁死。
- **重启/停止 nginx、fail2ban、cron** 等非 sub2api 服务（nginx 改配置先 `nginx -t` 再 `reload`）。
- **操作数据库数据**：清库、migrate、删表、改 superuser。
- **把** `8080` **暴露公网**：只绑 `127.0.0.1`，经 nginx 反代。
- **删除任何日志/数据/备份**：`data/`、`postgres_data/`、`redis_data/`、`backups/`、`ui/releases/`、部署目录 `*.bak*`。
- **对其它服务器（含 Ravi-server）做任何操作**。

### 🔒 安全红线

- **绝不把** sub2api 的 `.env`、`config.yaml`、凭证文件内容**打印到对话或写进工作区文件**；只引用路径，用值时在服务器上看。
- SSH 私钥泄漏 = 服务器失守；各人保护好自己本地的 SSH 私钥，只读权限不得放宽。
- 命令输出含敏感值先脱敏再展示。

---

## 上游模型同步流程（统一 SOP）

> 上游供应商新增/下线模型时，一律走本流程。**核心原则：以上游 `/v1/models` 实测供给为准，上游有什么就接什么**，不用本站现有模型清单反推。倍率含义、汇率等无法从现有配置确认的，**先问用户，不自行猜测**。逐轮变更历史与详细证据见根目录 `agent.md`（本地记录，不入版本库）。

**① 补账号** —— 一个上游 key 一条账号，`platform` 决定它能挂哪些模型（openai / deepseek / zhipu / kimi / minimax）。导入前按 `base_url` + `credentials` 查重，避免重复创建或覆盖。账号的 `model_mapping` 是**扁平**结构 `{本站模型名: 上游模型名}`，只列该上游**实测能调**的模型。

**② 命名** —— 账号名 = `API 端点 + 倍率`（如 `https://api.auash.com-0038`），倍率保留原始写法、不转小数。倍率只体现在**账号名**里；`rate_multiplier` 字段是计费倍率，按用户指示填 `1.0`，不擅自写入。对外模型名与上游名可不同，靠 `model_mapping` 做别名（如上游真实名 `kimi-k3-1`）。

**③ 导入** —— key 只用于写库，**执行结果中不明文展示**；凭证不打印、不写入工作区。写库前先对 `accounts`、`groups`、`channels`、`channel_model_pricing`、`composite_model_routes`、`channel_groups` 做表级快照 `*_bak_<日期>_<用途>`。

**④ 更新渠道 / 价格 / 广场** —— **六处必须同步，缺一处就调不通**：

1. `accounts.credentials.model_mapping`（扁平）
2. `groups.model_pricing`（分组价卡）
3. `groups.model_allowlist`（`{models:[],enabled:bool}`）
4. `composite_model_routes`（仅聚合组需要，非聚合组靠白名单+账号映射）
5. `channels.model_mapping`（**嵌套** `{platform:{模型:上游名}}`）
6. `channel_model_pricing`（渠道价卡）

- **价格**：官方 CNY 数值直接当 USD 数值（1:1），写入时**除以 1e6**（字段是 USD/token）。每次改价**重新核实官方页**，不沿用旧快照。国模现行价目表见 `agent.md`。
- **广场**：模型广场 = 渠道映射 ∩ 分组白名单 ∩ 平台匹配；**分组必须关联渠道**才进广场（`channel_groups.group_id` 是 UNIQUE，一个组至多一个渠道）。

**⑤ 刷新缓存（最容易漏，漏了就"假装上游不可用"）** —— 渠道映射走**进程内缓存**，改库后必须发布失效消息：

```bash
docker exec sub2api-redis redis-cli PUBLISH channel_cache_updated refresh   # 必须，往 scheduler_outbox 插同名记录无效
```

账号/分组变更后另需重建调度快照：向 `scheduler_outbox` 插 `full_rebuild`。

**⑥ 验证** —— 建**临时 key** 走 `127.0.0.1:8080` 端到端调用，覆盖**独立组与聚合组**，验完立即软删。核对 `/v1/models` 与配置一致、`usage_logs` 计费符合价卡。**直连上游复测做对照**：直连 200 而走本站失败 → 问题在本站（多半缓存未刷新），不是上游。

**关键陷阱**（完整 12 条见 `agent.md`）：`jsonb ||` 对同层同名 key 是**替换**不是合并（改嵌套用 `jsonb_set`）；**分组白名单 `model_allowlist.enabled=true` 同时约束展示与调度**——广场/`/v1/models` 会过滤，网关请求也会被 `GroupModelAllowlist` 中间件拦截并返回 404 `Model %q is not available for this group`（已实测），启用前务必确认该组现有 key 不会被打断；「某上游不提供某模型」≠「该模型全站下架」，移除范围限定在对应账号；`sched:acc:*` 在 Redis 明文存 api_key，排查只取键名、不 `GET` 打印。

## 6. 常用速查

```bash
# 进服务器（us-server 别名在你的本地 SSH 配置中定义）
ssh us-server

# sub2api 后端
ssh us-server 'cd /opt/sub2api-deploy && docker compose ps'
ssh us-server 'curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/health'
ssh us-server 'docker exec sub2api /app/main --version'

# UI
ssh us-server 'readlink /opt/sshzyu-ui/current && ls /opt/sshzyu-ui/releases/'

# 站点可达性
curl -s -o /dev/null -w "%{http_code}\n" https://sshzyu.com/health

# 本地栈
docker compose ps
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/health
```

> 拿不准就停下来问，不要凭猜测动手。本工作区只服务 us-server。

&nbsp;
