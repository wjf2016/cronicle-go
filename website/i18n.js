export const SITE_CONFIG = {
  githubRepo: 'wjf2016/cronicle-go',
  githubUrl: 'https://github.com/wjf2016/cronicle-go',
  githubIssuesUrl: 'https://github.com/wjf2016/cronicle-go/issues',
  licenseUrl: 'https://opensource.org/licenses/MIT',
};

export const TRANSLATIONS = {
  'zh-CN': {
    meta: {
      title: 'Cronicle Go — 零外部依赖的单机定时任务调度与执行平台',
      description:
        '基于 Go + Vue 3 完全重构的单机版 Cronicle 调度平台，单文件二进制零外部运行时依赖，原生支持 Windows 与 Linux。',
    },
    nav: {
      skip: '跳转到正文',
      features: '核心特性',
      comparison: '原版对比',
      plugins: '插件协议',
      deploy: '部署构建',
      docs: '文档',
      star: 'Star',
      starAria: '在 GitHub 上为 wjf2016/cronicle-go 点赞 Star',
      quickStart: '快速开始',
      langSwitch: 'EN',
      langAria: 'Switch to English',
      menuOpen: '展开导航',
      menuClose: '收起导航',
    },
    hero: {
      meta: 'MIT 开源 · Windows / Linux · 单文件二进制 · 零外部依赖',
      pauseBtn: '暂停轮播',
      playBtn: '继续轮播',
      titlePrefix: '单机、零依赖的',
      titleSuffix: '平台',
      rotatingWords: ['定时调度', '任务编排', '跨平台执行', '实时观测'],
      descLine1:
        '无需预装 Node.js、无需 CGO、无需外部数据库，单个可执行文件内置 Vue 3 控制台与嵌入式 SQLite。',
      descLine2:
        '专为单机自动化与轻量快速部署而生，无论本地主机还是公网云服务器均可开箱即用，解决原版 Windows 兼容与繁琐部署痛点。',
      ctaPrimary: '获取与快速开始',
      ctaSecondary: '查看原版对比',
      cmdLabel: '一键构建双端单文件：',
      cmdText: '.\\build.ps1',
      copyBtn: '复制',
      copiedBtn: '已复制',
    },
    workbench: {
      navOverview: '概览',
      navSchedule: '调度计划',
      navHistory: '历史记录',
      navAccount: '个人账户',
      schedulerOn: '调度器运行中',
      schedulerOff: '调度器已暂停',
      langLabel: '中文',
      themeLabel: '主题',
      themeAria: '切换控制台预览明暗主题',
      runNow: '立即运行',
      runningNow: '运行中',
    },
    features: {
      eyebrow: 'Architecture & Capabilities',
      title: '为单机交付重新设计的全部核心能力',
      sub: '保留 Cronicle 最受喜爱的调度心智模型，同时用现代 Go + Vue 3 工程栈消除运维负担。',
      items: [
        {
          title: '单文件零外部运行时依赖',
          desc: '通过 embed.FS 将 Vite 8 + Vue 3 前端内嵌至二进制，并采用纯 Go + WASM 嵌入式 SQLite（WAL 模式），无需 Node.js、gcc 或外部数据库。',
          tag: 'CGO_ENABLED=0',
        },
        {
          title: '一等公民支持 Windows & Linux',
          desc: 'Windows 默认 cmd.exe 自动注入 chcp 65001 并对输出做 UTF-8 / GB18030 容错转码；支持切换 PowerShell、sh、bash，告别中文乱码。',
          tag: 'cmd / PowerShell / sh',
        },
        {
          title: '完整分钟级调度与补跑机制',
          desc: '支持日历规则、独立时区、null 按需执行、5 段式 Crontab 导入、Catch Up 错峰补跑、Time Machine 事件时钟重置与 FIFO 持久化队列。',
          tag: 'Catch Up · Time Machine',
        },
        {
          title: 'Detached 分离作业与链式反应',
          desc: '通过自举子命令 cronicle __runner 在独立进程组保活作业，主服务重启不中断；支持成功/失败 Chain Reaction 链式触发与上下文传递。',
          tag: 'cronicle __runner',
        },
        {
          title: '进程树资源守卫与实时日志',
          desc: '基于 gopsutil 监控子进程树 CPU 与 RSS 内存超限中止；原生 WebSocket 推送实时日志并自动剥离 ANSI 控制符，搭配 ECharts 趋势图表。',
          tag: 'gopsutil · StripANSI',
        },
        {
          title: '单管理员隔离与作用域 API 密钥',
          desc: '首次启动生成 12 位随机管理员密码；系统强制仅存唯一管理员；普通用户可在个人账户管理 API 密钥，实时按所属用户权限取交集生效。',
          tag: 'RBAC · Scoped Keys',
        },
      ],
    },
    comparison: {
      eyebrow: 'Why Cronicle Go',
      title: '与原版 Cronicle (Node.js) 对比：直击部署与运维痛点',
      sub: '如果你只需要稳定可靠的单机定时调度与极简运维部署（无论是本地主机还是公网云服务器），原版 Node.js 集群体系都带来了大量不必要的复杂度。',
      caption: '原版 Cronicle (v0.9.x) 与 Cronicle Go 的核心工程维度对比',
      colDimension: '对比维度',
      colOld: '原版 Cronicle (Node.js)',
      colNew: 'Cronicle Go (本版本)',
      rows: [
        {
          dim: '部署与运行依赖',
          old: '需预装 Node.js (>=22.12.0) 与 npm，手动执行 npm install、bin/build.js 与 /opt/cronicle/bin/control.sh setup；脚本强依赖固定目录结构与 PID 文件。',
          neu: '单文件二进制开箱即用。前端与 SQLite 均已内嵌，首次启动自动生成相对路径配置 cronicle.yaml 与随机初始密码，整目录复制即可迁移。',
        },
        {
          dim: 'Windows 兼容性',
          old: '仅官方支持 POSIX 系统（Linux / macOS）。内置 Shell 插件写入 .sh 脚本，control.sh 依赖 bash 与 ps，原生 Windows 无法直接运行。',
          neu: 'Windows 与 Linux 同等原生支持：内置 cmd.exe (.bat + chcp 65001)、PowerShell 与 UTF-8/GB18030 转码，启动后自动唤起本机浏览器。',
        },
        {
          dim: '数据持久化',
          old: 'pixl-server-storage 在磁盘产生大量零散 JSON 文件与自定义分页索引（需依赖 storage-cli / storage-repair 维护），或外接 Couchbase / S3。',
          neu: '纯 Go 嵌入式 SQLite（cronicle.db，WAL 模式）支撑事务与历史多维筛选，仅作业输出保留 logs/jobs/*.log，备份迁移极简。',
        },
        {
          dim: '架构与启动速度',
          old: '强绑多节点集群协议：3014 端口 UDP 广播发现、主备选举等待、主机名 DNS 与时钟同步要求、代理下需配 web_direct_connect。',
          neu: '彻底精简为纯单机架构：无 UDP 广播与主备选举等待，秒级启动，单进程内稳定管理并发、排队与日志流。',
        },
        {
          dim: '内置插件与分离作业',
          old: 'shell-plugin.js、url-plugin.js、test-plugin.js 及 run-detached.js 均需启动 Node.js 子进程。',
          neu: '三大内置插件由 Go 原生实现且受只读保护；Detached 模式通过自身 __runner 子命令启动，完全不依赖 Node.js。',
        },
        {
          dim: '安全与界面生态',
          old: '默认初始化弱口令 admin / admin；基于 jQuery + Socket.IO + /api/app/* RPC，仅提供英文界面。',
          neu: '随机 12 位初始密码、登录防爆破限流、单管理员强约束；Vue 3 + Element Plus + ECharts + 原生 WebSocket + RESTful /api/v1/*，原生中英文与明暗主题。',
        },
      ],
      scopeNote:
        '架构取舍说明：为换取极致的单机可靠性与零依赖部署，Cronicle Go 主动移除了多机集群调度、主备故障转移与旧版 pixl-server-storage 文件目录直接导入能力（详见仓库 docs/adr/）。',
    },
    plugins: {
      eyebrow: 'Plugins & Integrations',
      title: '原生内置插件与标准 JSON Lines 扩展协议',
      sub: '开箱内置三大常用执行器，同时完全支持通过 stdin/stdout JSON Lines 接入 Python、Node.js、Go 或任意脚本。',
      copy: '复制代码',
      copied: '已复制',
      tabs: [
        {
          id: 'shell',
          label: 'Shell Script (跨平台)',
          title: '跨平台 Shell 与批处理脚本执行',
          desc: '根据操作系统与参数自动选择最佳解释器，自动解决 Windows 控制台中文编码与环境变量注入问题。',
          bullets: [
            'Windows 默认 cmd.exe（.bat 注入 chcp 65001），支持下拉切换 PowerShell / sh / bash',
            '对子进程 stdout/stderr 自动执行 UTF-8 / GB18030 容错转码与 ANSI 控制符剥离',
            '自动注入 CRONICLE、JOB_ID、EVENT_ID 及全部 JOB_PARAM_* 环境变量',
          ],
          lang: 'batch',
          codeTitle: 'builtin:shell — 环境变量与进度上报示例',
          code: `@echo off
echo [INFO] Running job %JOB_ID% for event: %EVENT_TITLE%
echo [INFO] Custom param target=%JOB_PARAM_TARGET%
echo 25%
REM 执行业务逻辑...
python sync_orders.py --env prod
echo 100%`,
        },
        {
          id: 'url',
          label: 'HTTP Request',
          title: '带占位符替换与正则断言的 HTTP 探测',
          desc: 'Go 原生 HTTP 客户端执行，无需外部 curl 或脚本，支持链式上下文变量替换与响应体正则匹配。',
          bullets: [
            '支持 GET / HEAD / POST / PUT / DELETE 与自定义请求头/请求体',
            '内置 [id]、[event_title]、[hostname]、[chain_code]、[chain_data/key] 占位符替换',
            '支持独立连接/请求超时、重定向跟随、跳过 SSL 校验及 success_match / error_match 正则',
          ],
          lang: 'yaml',
          codeTitle: 'builtin:url — Webhook / 链路下游请求配置',
          code: `method: POST
url: https://ops.internal/hooks/deploy?job=[id]
headers: |
  Content-Type: application/json
  X-Cronicle-Event: [event]
data: |
  {"status":"triggered","prev_code":"[chain_code]","release":"[chain_data/version]"}
timeout: 30
success_match: '"ok":\\s*true'`,
        },
        {
          id: 'external',
          label: '外部 JSONL 插件',
          title: '任意语言编写外部插件（pixl-json-stream 兼容）',
          desc: '通过 stdin 接收完整 Job JSON，向 stdout 逐行输出 JSON 控制进度、性能指标、表格/HTML 报告与链式数据。',
          bullets: [
            '自动解析直接填写的脚本路径（支持含空格路径、#! Shebang 与 Windows .bat/.cmd/.ps1）',
            '阻止命令行中的管道符与重定向元字符（| > < ; &），防止命令注入风险',
            '实时上报 progress、perf、table、html、chain_data 与最终 code/description',
          ],
          lang: 'python',
          codeTitle: 'plugin.py — 外部插件标准协议示例',
          code: `#!/usr/bin/env python3
import sys, json

job = json.loads(sys.stdin.readline())
print(json.dumps({"progress": 0.5}), flush=True)

# 上报性能耗时、表格报告与传递给下游 Chain 事件的数据
print(json.dumps({
    "complete": 1,
    "code": 0,
    "perf": {"total": 1.24, "db_query": 0.42, "http_sync": 0.68},
    "chain_data": {"batch_id": job["id"], "rows": 1280}
}), flush=True)`,
        },
        {
          id: 'notify',
          label: 'Webhook & SMTP',
          title: '事件生命周期通知与现代 SMTP 支持',
          desc: '同时支持事件级、分类级与全局通用 Webhook，以及支持 STARTTLS / 隐式 TLS (465) 的现代 SMTP 客户端。',
          bullets: [
            '严格对齐原版 Webhook 载荷语义：失败时 action 保持 job_complete，模板切换为 job_failure',
            '内置 [job_details_url]、[edit_event_url]、[event_title]、[code]、[description] 占位符',
            'SMTP 支持 none / starttls / tls、跳过自签证书校验及每日发信上限',
          ],
          lang: 'yaml',
          codeTitle: 'cronicle.yaml — 通知配置片段',
          code: `universal_web_hook: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
web_hook_text_templates:
  job_failure: "Job failed on [hostname]: [event_title]: Error [code]: [description] [job_details_url]"
smtp:
  enabled: true
  hostname: "smtp.example.com"
  port: 465
  tls_mode: "tls"
  from: "cronicle@example.com"`,
        },
      ],
    },
    deploy: {
      eyebrow: 'Deploy & Build',
      title: '几秒钟完成部署或源码构建',
      sub: '无论作为生产单机守护进程运行，还是基于源码二次开发与双端交叉编译，流程都极度克制清晰。',
      cards: [
        {
          title: '直接运行单文件可执行程序',
          badge: '零依赖 · 推荐',
          desc: '首次运行自动生成默认 cronicle.yaml（采用 data / logs / queue 相对路径）并打印随机生成的 admin 初始密码。',
          lang: 'bash',
          codeTitle: 'CLI 运行与常用参数',
          code: `# Linux 启动（默认监听 127.0.0.1:3012）
./cronicle-linux-amd64 -l 0.0.0.0 -p 3012

# Windows 启动（默认自动打开浏览器，可加 --no-open 关闭）
.\\cronicle.exe --base-url https://cron.example.com --no-open

# 启用 HTTPS 与调试日志
./cronicle-linux-amd64 --tls-cert cert.pem --tls-key key.pem --debug`,
        },
        {
          title: '从源码一键交叉编译与热重载开发',
          badge: 'Go 1.26+ · Vite 8',
          desc: '运行一键脚本自动构建前端并输出 CGO_ENABLED=0 静态双端产物；开发期支持 Vite 8 HMR 与 Go dev 构建标签。',
          lang: 'bash',
          codeTitle: '构建脚本 & 开发模式',
          code: `# Windows / Linux 一键交叉构建至 dist/
.\\build.ps1       # 输出 dist/cronicle.exe 与 dist/cronicle-linux-amd64
./build.sh        # Linux / macOS / Git Bash

# 开发模式（终端1 前端热更新 + 终端2 后端快速编译）
cd frontend && npm install && npm run dev
go run -tags dev ./cmd/cronicle --no-open --debug --data-dir ./dev_data`,
        },
      ],
    },
    oss: {
      title: '准备好用单文件替代繁琐的定时任务运维了吗？',
      desc: 'Cronicle Go 基于 MIT 协议开源。欢迎查看源码、阅读架构决策记录（ADR），或直接编译部署到你的 Windows / Linux 主机。',
      btnDocs: '阅读在线文档',
      btnRepo: 'GitHub 仓库 ↗',
      btnAdr: '查看架构决策 (ADR)',
    },
    docsPage: {
      metaTitle: '文档中心 — Cronicle Go',
      sidebarTitle: '文档目录',
      groupGettingStarted: '快速上手',
      groupFeatures: '核心功能用法',
      groupPlugins: '插件系统与开发',
      groupReference: '接口、架构与开源',
      navQuickStart: '快速启动与初始化',
      navCli: '命令行参数',
      navConfig: '配置文件说明',
      navScheduling: '定时调度与队列',
      navExecution: '分离作业与链式编排',
      navMonitoring: '监控、日志与通知',
      navSecurity: '安全、RBAC 与密钥',
      navBuiltinPlugins: '内置插件用法',
      navPluginDev: '自定义插件编写指南',
      navApi: 'REST API 与 WS',
      navAdr: '架构决策 (ADR)',
      navThirdParty: '第三方依赖声明',
      navGlossary: '领域词汇表',
      heroEyebrow: 'Documentation',
      heroTitle: 'Cronicle Go 使用、插件开发与架构文档',
      heroSub: '涵盖快速部署、CLI 参数、cronicle.yaml 全量配置、调度/链式/监控/RBAC 用法、自定义插件编写协议、REST API 与架构决策。',
      downloadCfg: '下载 cronicle.example.yaml',
    },
    footer: {
      desc: '基于 Go + Vue 3 完全重构的单机零依赖任务调度与执行平台。',
      colDocs: '文档与规范',
      colArch: '架构决策 (ADR)',
      colProject: '页面导航',
      colOpenSource: '开源项目',
      linksDocs: [
        { label: '快速启动与部署', href: './docs.html#quick-start' },
        { label: '命令行与配置详解', href: './docs.html#config' },
        { label: '自定义插件编写指南', href: './docs.html#plugin-dev' },
        { label: 'REST API 与 WebSocket', href: './docs.html#api' },
      ],
      linksArch: [
        { label: '0001 · 纯单机架构', href: './docs.html#adr' },
        { label: '0002 · 纯 Go 嵌入式 SQLite', href: './docs.html#adr' },
        { label: '0003 · RESTful API 与原生 WS', href: './docs.html#adr' },
        { label: '0004 · 原生插件与自举分离作业', href: './docs.html#adr' },
      ],
      linksProject: [
        { label: '核心特性', href: './index.html#features' },
        { label: '与原版对比', href: './index.html#comparison' },
        { label: '插件协议', href: './index.html#plugins' },
        { label: '部署与构建', href: './index.html#deploy' },
      ],
      linksOpenSource: [
        { label: 'GitHub 仓库 ↗', href: SITE_CONFIG.githubUrl, external: true },
        { label: 'Issues ↗', href: SITE_CONFIG.githubIssuesUrl, external: true },
        { label: 'MIT 许可证 ↗', href: SITE_CONFIG.licenseUrl, external: true },
        { label: '第三方依赖声明', href: './docs.html#third-party' },
      ],
      copyright: 'Cronicle Go · MIT License · v1.0.0-go',
      builtWith: 'Go 1.26 · Pure-Go SQLite · Vue 3 · Vite 8',
    },
  },
  en: {
    meta: {
      title: 'Cronicle Go — Zero-Dependency Standalone Task Scheduler & Runner',
      description:
        'A complete Go + Vue 3 rewrite of Cronicle into a single zero-dependency binary for Windows and Linux, with embedded SQLite and live WebSocket logs.',
    },
    nav: {
      skip: 'Skip to main content',
      features: 'Features',
      comparison: 'Comparison',
      plugins: 'Plugins',
      deploy: 'Deploy',
      docs: 'Docs',
      star: 'Star',
      starAria: 'Star wjf2016/cronicle-go on GitHub',
      quickStart: 'Quick Start',
      langSwitch: '中文',
      langAria: '切换为简体中文',
      menuOpen: 'Open menu',
      menuClose: 'Close menu',
    },
    hero: {
      meta: 'MIT Open Source · Windows / Linux · Single Binary · Zero Dependencies',
      pauseBtn: 'Pause motion',
      playBtn: 'Resume motion',
      titlePrefix: 'Standalone, zero-dependency',
      titleSuffix: 'platform',
      rotatingWords: ['task scheduler', 'job runner', 'workflow engine', 'live console'],
      descLine1:
        'No Node.js, no CGO, and no external database required. One executable bundles the Vue 3 Web UI and embedded SQLite.',
      descLine2:
        'Built for single-node automation and effortless delivery—eliminating original Cronicle deployment and Windows friction.',
      ctaPrimary: 'Quick Start & Build',
      ctaSecondary: 'Compare with Original',
      cmdLabel: 'Cross-compile single binaries:',
      cmdText: './build.sh',
      copyBtn: 'Copy',
      copiedBtn: 'Copied',
    },
    workbench: {
      navOverview: 'Overview',
      navSchedule: 'Schedule',
      navHistory: 'Completed',
      navAccount: 'My Account',
      schedulerOn: 'Scheduler On',
      schedulerOff: 'Scheduler Off',
      langLabel: 'English',
      themeLabel: 'Theme',
      themeAria: 'Toggle console preview light/dark theme',
      runNow: 'Run Now',
      runningNow: 'Running',
    },
    features: {
      eyebrow: 'Architecture & Capabilities',
      title: 'Re-engineered for single-node simplicity',
      sub: 'Keeps the familiar Cronicle scheduling model while replacing legacy Node.js cluster complexity with a modern Go + Vue 3 stack.',
      items: [
        {
          title: 'Single Binary, Zero Runtime',
          desc: 'Embeds the Vite 8 + Vue 3 SPA via Go embed.FS and pure-Go WASM SQLite (WAL mode). No Node.js, gcc/CGO, or external DB needed.',
          tag: 'CGO_ENABLED=0',
        },
        {
          title: 'First-Class Windows & Linux',
          desc: 'Defaults to cmd.exe (.bat with chcp 65001) and UTF-8 / GB18030 tolerant decoding on Windows, with PowerShell, sh, and bash support.',
          tag: 'cmd / PowerShell / sh',
        },
        {
          title: 'Full Calendar Timing & Catch Up',
          desc: 'Minute-level calendar rules, per-event timezones, null for on-demand events, 5-field Crontab import, Catch Up backfill, Time Machine, and FIFO queues.',
          tag: 'Catch Up · Time Machine',
        },
        {
          title: 'Detached Runner & Chain Reaction',
          desc: 'Self-bootstrapped cronicle __runner keeps detached jobs alive across restarts; supports success/error Chain Reaction triggers with chain_data.',
          tag: 'cronicle __runner',
        },
        {
          title: 'Process-Tree Guard & Live Logs',
          desc: 'Uses gopsutil to enforce CPU/memory limits across the entire child tree; streams ANSI-stripped logs over native WebSocket with ECharts graphs.',
          tag: 'gopsutil · StripANSI',
        },
        {
          title: 'Single-Admin & Scoped API Keys',
          desc: 'Generates a random 12-char admin password on first boot, enforces one sole admin, and lets users manage personal API keys scoped to their own privileges.',
          tag: 'RBAC · Scoped Keys',
        },
      ],
    },
    comparison: {
      eyebrow: 'Why Cronicle Go',
      title: 'Original Cronicle vs. Cronicle Go: Deployment Pain Points Solved',
      sub: 'When you want reliable single-server scheduling without maintaining a Node.js cluster, original Cronicle carries heavy operational overhead.',
      caption: 'Engineering comparison between original Cronicle (v0.9.x) and Cronicle Go',
      colDimension: 'Dimension',
      colOld: 'Original Cronicle (Node.js)',
      colNew: 'Cronicle Go (This Project)',
      rows: [
        {
          dim: 'Deployment & Runtime',
          old: 'Requires Node.js (>=22.12.0), npm install, bin/build.js, and /opt/cronicle/bin/control.sh setup/start with rigid /opt/cronicle/ & PID-file scripts.',
          neu: 'Drop-in single binary. Frontend and SQLite are embedded; first run generates portable relative-path cronicle.yaml and a random admin password.',
        },
        {
          dim: 'Windows Support',
          old: 'POSIX-only (Linux/macOS). Shell plugin writes .sh files and control.sh relies on bash/ps, making native Windows unsupported.',
          neu: 'First-class Windows & Linux support: native cmd.exe (.bat + chcp 65001), PowerShell, GB18030→UTF-8 decoding, and auto-browser launch on Windows.',
        },
        {
          dim: 'Storage Engine',
          old: 'pixl-server-storage writes thousands of scattered JSON files and custom list indexes (needing storage-cli / repair scripts), or external Couchbase/S3.',
          neu: 'Pure-Go embedded SQLite (cronicle.db, WAL mode) for ACID transactions and fast filtering, plus logs/jobs/*.log for streaming console output.',
        },
        {
          dim: 'Architecture & Startup',
          old: 'Built-in cluster machinery: UDP broadcast on port 3014, primary election wait on startup, DNS hostname & clock-sync rules, web_direct_connect quirks.',
          neu: 'Streamlined standalone architecture: zero election delay, starts instantly, manages concurrency, queues, and live logs cleanly in one process.',
        },
        {
          dim: 'Plugins & Detached Mode',
          old: 'Built-in plugins (shell/url/test-plugin.js) and run-detached.js all spawn Node.js processes.',
          neu: 'Three native Go built-in plugins (read-only protected) + self-bootstrapped __runner subcommand for detached jobs without Node.js.',
        },
        {
          dim: 'Security & UI Stack',
          old: 'Default setup creates admin / admin; legacy jQuery + Socket.IO + /api/app/* RPC; English-only UI.',
          neu: 'Random 12-char initial password, login rate limiting, single-admin isolation; Vue 3 + Element Plus + ECharts + native WS + REST /api/v1/* with EN/ZH & themes.',
        },
      ],
      scopeNote:
        'Scope Note: To preserve single-node reliability and zero-friction deployment, multi-server clustering, master/backup failover, and direct import of legacy pixl-server-storage directories are intentionally out of scope (see docs/adr/).',
    },
    plugins: {
      eyebrow: 'Plugins & Integrations',
      title: 'Native Built-in Plugins & Standard JSON Lines Protocol',
      sub: 'Three zero-dependency Go executors out of the box, plus full support for external scripts in Python, Node.js, Go, or any language.',
      copy: 'Copy code',
      copied: 'Copied',
      tabs: [
        {
          id: 'shell',
          label: 'Shell Script (Cross-OS)',
          title: 'Cross-Platform Shell & Batch Execution',
          desc: 'Selects the right shell automatically per OS while handling Windows console encoding and Cronicle environment variables.',
          bullets: [
            'Windows defaults to cmd.exe (.bat with chcp 65001) and supports switching to PowerShell / sh / bash',
            'Automatic UTF-8 / GB18030 tolerant decoding and ANSI escape sequence stripping (StripANSI)',
            'Injects CRONICLE, JOB_ID, EVENT_ID, and all JOB_PARAM_* environment variables',
          ],
          lang: 'batch',
          codeTitle: 'builtin:shell — Environment & Progress Reporting',
          code: `@echo off
echo [INFO] Running job %JOB_ID% for event: %EVENT_TITLE%
echo [INFO] Target param=%JOB_PARAM_TARGET%
echo 25%
REM Run workload...
python sync_orders.py --env prod
echo 100%`,
        },
        {
          id: 'url',
          label: 'HTTP Request',
          title: 'HTTP Probes with Placeholders & Regex Assertions',
          desc: 'Executed natively by Go net/http with variable substitution, timeout controls, and response regex validation.',
          bullets: [
            'Supports GET / HEAD / POST / PUT / DELETE with custom headers and request bodies',
            'Substitutes [id], [event_title], [hostname], [chain_code], and [chain_data/key] placeholders',
            'Configurable connect/request timeouts, redirect following, SSL bypass, and success/error regex match',
          ],
          lang: 'yaml',
          codeTitle: 'builtin:url — Webhook / Chained HTTP Call',
          code: `method: POST
url: https://ops.internal/hooks/deploy?job=[id]
headers: |
  Content-Type: application/json
  X-Cronicle-Event: [event]
data: |
  {"status":"triggered","prev_code":"[chain_code]","release":"[chain_data/version]"}
timeout: 30
success_match: '"ok":\\s*true'`,
        },
        {
          id: 'external',
          label: 'External JSONL Plugin',
          title: 'Write Plugins in Any Language (pixl-json-stream compatible)',
          desc: 'Reads full Job JSON from stdin and writes JSON Lines to stdout for live progress, perf metrics, reports, and chain data.',
          bullets: [
            'Resolves direct script paths automatically (handles spaces, #! Shebang, and .bat/.cmd/.ps1 on Windows)',
            'Blocks unsafe shell pipes and redirect metacharacters (| > < ; &) in plugin command strings',
            'Reports progress, perf, table, html, chain_data, and final code/description in real time',
          ],
          lang: 'python',
          codeTitle: 'plugin.py — External Plugin JSONL Contract',
          code: `#!/usr/bin/env python3
import sys, json

job = json.loads(sys.stdin.readline())
print(json.dumps({"progress": 0.5}), flush=True)

# Report perf breakdown, reports, and downstream chain_data
print(json.dumps({
    "complete": 1,
    "code": 0,
    "perf": {"total": 1.24, "db_query": 0.42, "http_sync": 0.68},
    "chain_data": {"batch_id": job["id"], "rows": 1280}
}), flush=True)`,
        },
        {
          id: 'notify',
          label: 'Webhook & SMTP',
          title: 'Lifecycle Webhooks & Modern SMTP Mailer',
          desc: 'Supports event, category, and global universal_web_hook targets plus STARTTLS and implicit TLS (port 465) email alerts.',
          bullets: [
            'Preserves original Cronicle webhook semantics (failed jobs keep action="job_complete" while rendering job_failure template)',
            'Includes [job_details_url], [edit_event_url], [event_title], [code], and [description] variables',
            'Modern SMTP supports none / starttls / tls, optional skip_cert_verify, and max_emails_per_day',
          ],
          lang: 'yaml',
          codeTitle: 'cronicle.yaml — Notification Configuration',
          code: `universal_web_hook: "https://hooks.example.com/cronicle"
web_hook_text_templates:
  job_failure: "Job failed on [hostname]: [event_title]: Error [code]: [description] [job_details_url]"
smtp:
  enabled: true
  hostname: "smtp.example.com"
  port: 465
  tls_mode: "tls"
  from: "cronicle@example.com"`,
        },
      ],
    },
    deploy: {
      eyebrow: 'Deploy & Build',
      title: 'Deploy in seconds or cross-compile from source',
      sub: 'Run a single portable binary in production, or develop locally with Vite 8 HMR and Go live reload.',
      cards: [
        {
          title: 'Run the Single Binary Directly',
          badge: 'Zero Deps · Recommended',
          desc: 'First launch generates a portable cronicle.yaml (relative data/logs/queue paths) and prints a random initial admin password.',
          lang: 'bash',
          codeTitle: 'CLI Flags & Startup',
          code: `# Linux (default listen 127.0.0.1:3012)
./cronicle-linux-amd64 -l 0.0.0.0 -p 3012

# Windows (opens browser automatically unless --no-open is set)
.\\cronicle.exe --base-url https://cron.example.com --no-open

# Enable HTTPS and debug logging
./cronicle-linux-amd64 --tls-cert cert.pem --tls-key key.pem --debug`,
        },
        {
          title: 'Cross-Compile & Local Development',
          badge: 'Go 1.26+ · Vite 8',
          desc: 'One-command scripts build frontend/dist and compile static CGO_ENABLED=0 binaries for Windows and Linux into dist/.',
          lang: 'bash',
          codeTitle: 'Build Scripts & Dev Mode',
          code: `# Build dist/cronicle.exe and dist/cronicle-linux-amd64
.\\build.ps1       # Windows PowerShell
./build.sh        # Linux / macOS / Git Bash

# Dev mode (Terminal 1: Vite 8 HMR + Terminal 2: Go dev tag)
cd frontend && npm install && npm run dev
go run -tags dev ./cmd/cronicle --no-open --debug --data-dir ./dev_data`,
        },
      ],
    },
    oss: {
      title: 'Ready to simplify single-node job scheduling?',
      desc: 'Cronicle Go is open source under the MIT License. Explore the README, read the Architecture Decision Records, or build your own binary today.',
      btnDocs: 'Browse Docs',
      btnRepo: 'GitHub Repo ↗',
      btnAdr: 'Explore ADRs',
    },
    docsPage: {
      metaTitle: 'Documentation — Cronicle Go',
      sidebarTitle: 'Contents',
      groupGettingStarted: 'Getting Started',
      groupFeatures: 'Core Usage',
      groupPlugins: 'Plugins & SDK',
      groupReference: 'API, ADR & Open Source',
      navQuickStart: 'Quick Start & Init',
      navCli: 'CLI Reference',
      navConfig: 'Configuration',
      navScheduling: 'Scheduling & Queues',
      navExecution: 'Detached, Retries & Chains',
      navMonitoring: 'Limits, Logs & Alerts',
      navSecurity: 'Security, RBAC & API Keys',
      navBuiltinPlugins: 'Built-in Plugins',
      navPluginDev: 'Writing Custom Plugins',
      navApi: 'REST API & WS',
      navAdr: 'Architecture (ADRs)',
      navThirdParty: 'Third-Party Notices',
      navGlossary: 'Domain Glossary',
      heroEyebrow: 'Documentation',
      heroTitle: 'Cronicle Go User Guide, Plugin SDK & Architecture',
      heroSub: 'Covers quick deployment, CLI flags, cronicle.yaml fields, scheduling/chaining/monitoring/RBAC guides, custom plugin protocol, REST API, and ADRs.',
      downloadCfg: 'Download cronicle.example.yaml',
    },
    footer: {
      desc: 'A standalone, zero-dependency task scheduler and job runner rewritten in Go + Vue 3.',
      colDocs: 'Documentation',
      colArch: 'Architecture (ADR)',
      colProject: 'Navigation',
      colOpenSource: 'Open Source',
      linksDocs: [
        { label: 'Quick Start & Deploy', href: './docs.html#quick-start' },
        { label: 'CLI & Configuration', href: './docs.html#config' },
        { label: 'Writing Custom Plugins', href: './docs.html#plugin-dev' },
        { label: 'REST API & WebSocket', href: './docs.html#api' },
      ],
      linksArch: [
        { label: '0001 · Standalone Architecture', href: './docs.html#adr' },
        { label: '0002 · Pure-Go SQLite Storage', href: './docs.html#adr' },
        { label: '0003 · REST API & Native WS', href: './docs.html#adr' },
        { label: '0004 · Native Plugins & __runner', href: './docs.html#adr' },
      ],
      linksProject: [
        { label: 'Core Features', href: './index.html#features' },
        { label: 'Original vs. Go', href: './index.html#comparison' },
        { label: 'Plugins & Protocol', href: './index.html#plugins' },
        { label: 'Deploy & Build', href: './index.html#deploy' },
      ],
      linksOpenSource: [
        { label: 'GitHub Repository ↗', href: SITE_CONFIG.githubUrl, external: true },
        { label: 'Issues ↗', href: SITE_CONFIG.githubIssuesUrl, external: true },
        { label: 'MIT License ↗', href: SITE_CONFIG.licenseUrl, external: true },
        { label: 'Third-Party Notices', href: './docs.html#third-party' },
      ],
      copyright: 'Cronicle Go · MIT License · v1.0.0-go',
      builtWith: 'Go 1.26 · Pure-Go SQLite · Vue 3 · Vite 8',
    },
  },
};

export const WORKBENCH_EVENTS = [
  {
    id: 'emwygla3u07',
    titleZh: '每日数据库快照备份',
    titleEn: 'Daily SQLite Snapshot Backup',
    plugin: 'Shell Script',
    timingZh: '每天 02:30 (Asia/Shanghai)',
    timingEn: 'Daily at 02:30 (Asia/Shanghai)',
    status: 'OK',
    statusClass: 'ok',
    lastElapsed: '1.84s',
    category: 'general',
    concurrencyZh: 'max_children=1 · FIFO 队列 (max 10)',
    concurrencyEn: 'max_children=1 · FIFO Queue (max 10)',
    chainZh: '成功后 -> 推送备份告警',
    chainEn: 'On Success -> Notify Backup Webhook',
    logPreview: `[2026-11-30 02:30:00] Starting backup for data/cronicle.db
[2026-11-30 02:30:01] VACUUM INTO snapshots/cronicle-20261130.db
[2026-11-30 02:30:01] Verified checksum: sha256:9f82a4...c10e
[2026-11-30 02:30:01] Backup completed cleanly (1.84s)`,
  },
  {
    id: 'ev8k2m9p1a',
    titleZh: '订单网关健康巡检',
    titleEn: 'Order Gateway Health Probe',
    plugin: 'HTTP Request',
    timingZh: '每 5 分钟',
    timingEn: 'Every 5 minutes',
    status: 'OK',
    statusClass: 'ok',
    lastElapsed: '0.24s',
    category: 'general',
    concurrencyZh: 'max_children=2 · 超时 15s',
    concurrencyEn: 'max_children=2 · Timeout 15s',
    chainZh: '失败后 -> 触发告警工单',
    chainEn: 'On Failure -> Trigger Alert Ticket',
    logPreview: `Sending HTTP GET to URL:
https://api.internal/health?job=jm9x42k
Response Status: HTTP 200 200 OK (0.241s)
Response Body:
{"status":"healthy","db":"ok","latency_ms":12}
Regex success_match '"status":\\s*"healthy"' matched.`,
  },
  {
    id: 'ev4q7r1z0b',
    titleZh: 'Windows 日志归档脚本',
    titleEn: 'Windows Log Archive (.bat)',
    plugin: 'Shell Script',
    timingZh: '今天 21:50 (Detached)',
    timingEn: 'Today 21:50 (Detached)',
    status: 'DETACHED',
    statusClass: '',
    lastElapsed: '12.40s',
    category: 'ops',
    concurrencyZh: 'Detached (__runner) · 重启不中断',
    concurrencyEn: 'Detached (__runner) · Survives Restart',
    chainZh: '无链式下游',
    chainEn: 'No chain target',
    logPreview: `[cmd.exe] chcp 65001 >nul
正在扫描 logs\\archive 待压缩文件...
已归档 42 个日志分片至 D:\\archives\\2026-11.zip
[Detached Runner] Exit code 0 reported back to engine.`,
  },
  {
    id: 'ev9p0t3w2c',
    titleZh: '压测与报告生成示例',
    titleEn: 'Benchmark & HTML Report Sim',
    plugin: 'Test Plugin',
    timingZh: '按需执行 (timing: null)',
    timingEn: 'On Demand (timing: null)',
    status: 'READY',
    statusClass: 'ok',
    lastElapsed: '5.02s',
    category: 'general',
    concurrencyZh: '内存限制 1 GB · 持续 0s',
    concurrencyEn: 'Memory Limit 1 GB · Sustain 0s',
    chainZh: '输出 Perf + Table + HTML 报告',
    chainEn: 'Emits Perf + Table + HTML Report',
    logPreview: `Test Plugin started (duration=5s, action=Success, burn=false)
[perf] total=5.02s db_query=1.25s log_read=0.75s http_post=1.76s
Test Plugin finished in 5.02s`,
  },
];

export const WORKBENCH_KEYS = [
  {
    id: 'ak_ci_deploy',
    title: 'CI/CD Deploy Trigger',
    owner: 'dev_ops',
    masked: 'ak_live_••••••••••••9c4f',
    raw: 'ak_live_84b1e7c03d2a49c4f',
    privs: ['run_events', 'create_events'],
    noteZh: '仅限登录会话管理 · 实时与所属用户权限取交集 · 禁止 admin',
    noteEn: 'Managed via session only · Intersected with owner privileges · Never admin',
  },
  {
    id: 'ak_monitor_ro',
    title: 'Prometheus Probe',
    owner: 'admin',
    masked: 'ak_live_••••••••••••31a8',
    raw: 'ak_live_27f90a4e812c031a8',
    privs: ['run_events'],
    noteZh: '不可调用 /api/v1/users 等管理员接口 · 不可管理 API 密钥',
    noteEn: 'Blocked from admin endpoints (/api/v1/users, etc.) & key management',
  },
];
