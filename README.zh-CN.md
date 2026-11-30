# Cronicle Go

[English](./README.md) | [简体中文](./README.zh-CN.md)

**Cronicle Go** 是基于 **Go + Vue 3** 完全重构的单机版定时任务调度与作业执行平台，灵感源自并架构重构自经典开源项目 [Cronicle](https://github.com/jhuckaby/Cronicle)。

项目将后端服务、纯 Go 嵌入式 SQLite 数据库以及前端 SPA 静态资源全部打包为**零外部运行时依赖的单个可执行文件**（支持 **Windows** 与 **Linux**），开箱即用，无需预装 Node.js、无需 CGO 工具链、也无需配置外部数据库。

---

## 为什么做 Cronicle Go？（与原版对比及解决的痛点）

原版 Node.js Cronicle（`v0.9.x`）功能完善，但在单机轻量部署、跨机器迁移以及 Windows 平台落地时存在较高的环境依赖与运维门槛。**Cronicle Go** 针对这些核心痛点进行了彻底重构：

| 对比维度 | 原版 Cronicle (Node.js) | Cronicle Go (本项目) |
| :--- | :--- | :--- |
| **部署与运行依赖** | 依赖预装 Node.js (`>=22.12.0`) 与 npm，需执行 `npm install`、`node bin/build.js` 及 `/opt/cronicle/bin/control.sh setup/start`；启动脚本强绑定 `/opt/cronicle/` 目录习惯与 PID 文件机制。 | **单文件二进制，零外部运行时依赖。** 前端资源 (`embed.FS`) 与 SQLite（纯 Go WASM 驱动）直接内嵌于单个可执行文件中，复制即可运行。 |
| **Windows 兼容性** | 仅支持 POSIX 系统（Linux / macOS）。内置 Shell 插件硬编码写入 `.sh` 文件，启停脚本 `control.sh` 依赖 bash/`ps`，无法原生在 Windows 上运行。 | **原生一等公民支持 Windows 与 Linux。** Windows 下默认 `cmd.exe`（自动注入 `chcp 65001` 并兼容 UTF-8 / GB18030 转码防中文乱码），支持切换 PowerShell/`sh`/`bash`、智能解析脚本路径与 Shebang，且支持启动自动打开浏览器。 |
| **持久化存储** | 使用 `pixl-server-storage` 在磁盘生成大量零散 JSON 文件与自定义分页索引列表（需配合 `storage-cli` / `storage-repair` 工具维护），或依赖外部 Couchbase / S3。 | **纯 Go 嵌入式 SQLite（`cronicle.db`，WAL 模式）** 承载所有结构化数据与事务（如用户改名级联更新），作业控制台日志保留为 `logs/jobs/*.log`，单文件即可轻松备份迁移。 |
| **架构与启动体验** | 内建多节点集群机制（3014 端口 UDP 广播自动发现、主备选举等待、主机名 DNS 解析与时钟同步要求、反向代理下的 `web_direct_connect` 限制），单机场景也有启动选举等待与配置负担。 | **精简为纯单机架构。** 移除多节点通信、UDP 广播与主备选举延迟，秒级启动，在单进程内完成调度、并发排队与实时日志推送。 |
| **内置插件与分离作业** | 内置插件（`shell-plugin.js` / `url-plugin.js` / `test-plugin.js`）与 `run-detached.js` 均依赖 Node.js 进程运行。 | **Go 原生内置三大插件** + **自举 `__runner` 子命令** 实现 Detached 分离式作业，主服务重启后仍可存活并自动重新接管追踪。 |
| **安全与权限机制** | 初始化默认创建弱口令账号 `admin` / `admin`。 | 首次启动**自动生成 12 位随机 `admin` 初始密码**并打印到终端；支持登录防爆破限流、**单管理员强约束隔离**与**个人 API 密钥管理**。 |
| **前端界面与通信协议** | 基于 jQuery + Chart.js 2 + Socket.IO 与 `/api/app/*` RPC 接口，仅支持英文界面。 | **Vue 3 + Vite 8 + TypeScript + Element Plus + ECharts 6**，采用**原生 WebSocket**（`/ws`）与语义清晰的 **RESTful API**（`/api/v1/*`），内置在线 **API 文档**、**中英文切换**与 **浅色/深色/跟随系统主题**。 |

> **边界说明**：为保持单机极简部署体验，本项目有意识地移除了多节点集群、主备故障转移、UDP 自动发现及旧版 `pixl-server-storage` 目录直接读写能力（详见 [ADR-0001](./docs/adr/0001-standalone-single-node-architecture.md) 与 [ADR-0002](./docs/adr/0002-pure-go-sqlite-storage.md)）。

---

## 核心特性

### 调度与执行引擎
- **精准时间规则**：支持分钟级日历条件（分/时/日/周/月/年）与独立事件时区；支持将 `timing` 设为 `null` 作为**按需执行（On-Demand）**事件，或 `{}` 作为每分钟触发事件。
- **Crontab 导入与快捷预设**：支持解析标准 5 段式 Crontab 表达式（`POST /api/v1/crontab/parse`）及快捷时间预设（如“今日 21:50”）。
- **Catch Up 补跑与 Time Machine**：支持服务停机或禁用期间错过分钟的顺序补跑（`catch_up`），并支持通过 Time Machine 重置指定事件的调度游标时钟。
- **并发控制与持久化队列**：支持全局 `max_jobs`、分类 `max_children`、事件 `max_children` 并发限制，以及基于 SQLite 的 FIFO `event_queue` 队列缓冲（支持手动清空队列）。
- **失败重试与链式反应（Chain Reaction）**：支持配置 `retries` 与 `retry_delay`，并支持作业成功（`chain`）或失败（`chain_error`）后自动触发下游事件及传递 `chain_data` / `chain_params`。
- **Detached 分离式作业**：通过自举子命令（`cronicle __runner`）在独立进程组中执行作业，调度服务重启不中断任务，并在服务恢复后重新接管状态与归档。
- **事件复制与未保存临时覆盖运行**：支持一键复制现有事件；在事件编辑页可直接以当前未保存的表单参数临时覆盖执行一次并直达作业详情页。

### 原生内置插件与外部插件扩展
- **`Shell Script`（`shellplug` / `builtin:shell`）**：
  - **Windows**：默认使用 `cmd.exe`（`.bat` 自动注入 `chcp 65001` 并对控制台输出执行 UTF-8 / GB18030 容错转码），同时支持切换 `powershell`、`sh`、`bash` 或自动识别脚本首行 Shebang。
  - **Linux**：默认使用 `/bin/sh` 并支持 Shebang。
  - 支持日志自动加时间戳（`annotate`）及 JSON Lines 输出解析（`json`）。
- **`HTTP Request`（`urlplug` / `builtin:url`）**：
  - 支持 `GET` / `HEAD` / `POST` / `PUT` / `DELETE`、`[placeholder]` 占位符替换（`[id]`、`[event]`、`[event_title]`、`[hostname]`、`[now]`、`[chain_code]`、`[chain_description]`、`[chain_data/<key>]`）、自定义请求头与请求体、连接/请求超时、重定向跟随、跳过 SSL 证书校验及正则 `success_match` / `error_match` 断言。
- **`Test Plugin`（`testplug` / `builtin:test`）**：
  - 支持自定义耗时、实时进度上报、CPU/内存压测、`Success` / `Failure` / `Crash` 模拟及性能指标 / 表格 / HTML 报告输出。
- **内置插件只读保护**：三大内置插件（`builtin: true`）在前端与后端 API 均受到只读保护，禁止修改或删除，确保核心执行器稳定可靠。
- **外部任意插件协议**：支持通过 `stdin`/`stdout` JSON Lines 协议调用外部可执行程序或脚本（对齐 `pixl-json-stream` 语义：通过 `stdin` 传入完整 Job JSON，通过 `stdout` 实时上报进度、性能指标、表格/HTML 报告与链式数据）。内置 `resolveExternalCommand` 可自动解析直接填写的脚本路径（含空格路径、Shebang `#!`、Windows `.bat`/`.cmd`/`.ps1` 及扩展名回退），并拦截管道/重定向等不安全元字符。

### 资源监控、可观测性与通知
- **进程树资源超限保护**：基于 `gopsutil/v4` 实时采集子进程树 CPU 占比与 RSS 内存占用，支持按 `cpu_limit` / `memory_limit` 及持续时间 `cpu_sustain` / `memory_sustain` 自动中止失控作业，并支持 `log_max_size` 日志上限控制。
- **实时日志与可视化图表**：通过原生 WebSocket（`/ws`）实时推送作业进度与控制台日志流；自动剥离终端 ANSI 颜色/光标控制符（`StripANSI`）防止乱码；支持一键复制日志、HMAC 签名令牌下载日志，以及基于 ECharts 6 的单作业性能耗时分解图与历史 CPU/内存趋势图。
- **Webhook 与现代 SMTP 通知**：
  - **Webhook**：支持事件级、分类级及全局 `universal_web_hook`，支持 `[placeholder]` 模板（`job_start` / `job_complete` / `job_failure` / `job_launch_failure`）、`web_hook_custom_data` 与 `web_hook_config_keys`，并对齐原版语义（作业失败时请求体 `action` 仍保持 `"job_complete"`，文本模板按 `job_failure` 渲染）。
  - **SMTP**：支持 `none`、`starttls` 与隐式 `tls`（465 端口），支持自签证书跳过校验（`skip_cert_verify`）与每日邮件限额（`max_emails_per_day`）。

### 安全模型、RBAC 与个人 API 密钥
- **单管理员强约束隔离**：系统严格保证仅存在唯一一个管理员账号——禁止创建或提权第二个管理员，禁止停用、降权、删除或自主注销唯一管理员。
- **细粒度 RBAC 权限**：支持 `create_events`、`edit_events`、`delete_events`、`run_events`、`abort_events`、`state_update` 以及分类访问隔离（`cat_limit` + `cat_<id>`）。
- **个人 API 密钥管理**：普通已登录用户可在 **个人账户** 页面自主管理自己的 API 密钥（支持密钥脱敏开关与一键复制）。API 密钥**绝不允许**拥有管理员权限，无法调用管理员接口或管理 API 密钥本身，其最终生效权限会在每次请求时与所属用户的实时启用状态及权限取交集。

---

## 快速开始

### 1. 获取或编译二进制
从源码一键构建或使用预编译产物（参见 [从源码构建](#从源码构建)）。

### 2. 首次启动
直接运行可执行文件即可：

```powershell
# Windows (PowerShell / CMD)
.\cronicle.exe
```

```bash
# Linux
./cronicle-linux-amd64
```

若可执行文件同级目录尚未存在配置文件，程序首次启动时会自动完成：
1. 生成默认 `cronicle.yaml`（默认采用相对路径 `data`、`logs`、`queue`，方便整目录打包迁移到任意机器）。
2. 初始化嵌入式 SQLite 数据库（`data/cronicle.db`）、默认分类（`general`）以及三大原生内置插件。
3. 初始化唯一管理员账号 `admin`，生成 **12 位随机安全初始密码** 并打印在终端中。
4. 默认监听 `http://127.0.0.1:3012`（Windows 默认自动唤起浏览器，可通过 `--no-open` 关闭；Linux 始终不自动打开浏览器）。

---

## 命令行参数

```text
Cronicle Go 1.0.0-go - 单机定时任务调度与执行平台

用法:
  cronicle [参数]
  cronicle version

参数:
  -c, --config string     配置文件路径 (支持 .yaml / .yml / .json)
  -l, --listen string     监听网卡地址，仅支持 127.0.0.1 或 0.0.0.0
  -p, --port int          HTTP/HTTPS 监听端口 (默认 3012)
  -d, --data-dir string   数据目录路径
      --base-url string   外部访问基地址 (用于拼接 Webhook 等通知链接)
      --tls-cert string   TLS 证书路径
      --tls-key string    TLS 私钥路径
      --no-open           启动后不自动打开浏览器
      --debug             启用调试日志 (等价于 debug_level=9)
  -v, --version           显示版本信息
```

---

## 配置文件说明

未通过 `-c` / `--config` 指定路径时，程序会按顺序在可执行文件同级目录查找 `cronicle.yaml` -> `cronicle.yml` -> `config.json`；若均不存在则自动生成 `cronicle.yaml`。

仓库根目录提供了脱敏配置示例 [`cronicle.example.yaml`](./cronicle.example.yaml)，可复制后按需调整：

```bash
cp cronicle.example.yaml cronicle.yaml
```

核心配置项说明：
- **`listen_addr`**：严格限制为 `127.0.0.1`（仅本机访问）或 `0.0.0.0`（监听全部网卡）。
- **相对路径解析**：`data_dir`、`db_path`、`log_dir`、`queue_dir`、`tls_cert_file`、`tls_key_file` 均支持相对路径（生产构建相对于可执行文件所在目录解析，`dev` / `go run` 模式下相对于当前工作目录解析）。
- **`secret_key`**：用于会话与日志令牌的 HMAC 签名。留空或为 `CHANGE_ME` 时每次启动都会随机生成（会导致重启后已有登录会话失效），生产环境建议设为固定随机值（如 `openssl rand -hex 32`）。
- **`open_browser`**：默认不写入生成的配置中，由程序按操作系统自动适配（Windows 自动打开，Linux 不打开）；也可手动设为 `false` / `true` 覆盖（Linux 下始终禁止自动打开）。
- **`smtp`**：支持配置 `enabled`、`hostname`、`port`、`username`、`password`、`from`、`tls_mode`（`none` | `starttls` | `tls`）、`skip_cert_verify` 与 `max_emails_per_day`。

---

## 接口与实时通信概览

系统提供统一的 RESTful API（`/api/v1/*`）与原生 WebSocket（`/ws`），登录后可在 Web UI 内直接访问 **API 文档** 页面（`/#/admin/api-docs`）查看请求参数与响应示例：

- **鉴权方式**：支持 Session Cookie（`cronicle_session`）、`Authorization: Bearer <token>`、`X-Session-ID`，以及 `X-API-Key` 请求头或 `api_key` 查询参数。
- **主要端点分组**：
  - 健康检查与配置：`GET /api/v1/health`、`GET /api/v1/app/config`
  - 认证与个人账户：`POST /api/v1/auth/{login,register,logout}`、`GET /api/v1/auth/me`、`PUT/DELETE /api/v1/account`
  - 个人 API 密钥：`GET/POST/PUT/DELETE /api/v1/api-keys`
  - 事件与调度：`GET/POST/PUT/DELETE /api/v1/events`、`POST /api/v1/events/{id}/run`、`POST /api/v1/events/{id}/flush-queue`、`GET /api/v1/events/{id}/history`、`POST /api/v1/crontab/parse`
  - 作业与日志：`GET /api/v1/jobs/{active,history}`、`GET/PUT/DELETE /api/v1/jobs/{id}`、`POST /api/v1/jobs/{id}/abort`、`GET /api/v1/jobs/{id}/log`
  - 系统与管理：`GET/PUT /api/v1/system/state`、`GET /api/v1/system/status`、`GET /api/v1/system/activity`（管理员），以及 `/api/v1/users`、`/api/v1/categories`、`/api/v1/plugins` 管理接口。

---

## 本地开发与构建

### 环境要求
- **Go**：`1.26+`（参见 [`go.mod`](./go.mod)）
- **Node.js & npm**：仅在本地开发或构建前端资源时需要（运行时产物不需要 Node.js）

### 开发模式（前端 HMR + 后端热重载）

1. 终端 1 启动前端开发服务器（Vite 8，端口 `5173`，自动代理 `/api` 与 `/ws` 至 `127.0.0.1:3012`）：

```bash
cd frontend
npm install
npm run dev
```

2. 终端 2 在项目根目录启动后端（`dev` 构建标签跳过前端嵌入以加快编译）：

```bash
go run -tags dev ./cmd/cronicle --no-open --debug --data-dir ./dev_data
# 若已安装 air，可直接运行热重载（配置见 .air.toml）：
air
```

浏览器访问 `http://localhost:5173`。

### 从源码构建（一键生成双平台单文件）

构建脚本会自动编译 `frontend/dist`，并以 `CGO_ENABLED=0` 输出 Windows 与 Linux 单文件二进制至 `dist/`：

```powershell
# Windows (PowerShell)
.\build.ps1
```

```bash
# Linux / macOS / Git Bash
./build.sh
```

输出产物：
- `dist/cronicle.exe` (`windows/amd64`)
- `dist/cronicle-linux-amd64` (`linux/amd64`)

---

## 目录结构

```text
cronicle-go/
├── cmd/cronicle/           # 程序入口与 Detached __runner 子命令
├── internal/
│   ├── auth/               # bcrypt 密码、Session/API Key 鉴权、RBAC 与登录限流
│   ├── config/             # YAML/JSON 配置加载、CLI 覆盖与校验
│   ├── model/              # 核心领域模型定义
│   ├── monitor/            # 跨平台子进程树 CPU/内存监控 (gopsutil)
│   ├── notify/             # Webhook 模板/占位符渲染与现代 SMTP 邮件发送
│   ├── plugin/             # 原生 Go 插件 (Shell/URL/Test) 与外部 JSONL 插件执行器
│   ├── scheduler/          # 分钟级调度引擎、Catch Up、链式反应与队列控制
│   ├── server/             # RESTful API (/api/v1/*)、原生 WebSocket 与 SPA 托管
│   └── storage/            # 纯 Go 嵌入式 SQLite 存储与迁移
├── frontend/               # Vite 8 + Vue 3 + Pinia + Element Plus + ECharts 前端工程
├── docs/adr/               # 架构决策记录 (ADR)
├── embed.go / embed_dev.go # 前端静态资源条件嵌入
├── build.ps1 / build.sh    # Windows & Linux 一键构建脚本
├── cronicle.example.yaml   # 脱敏配置示例文件
└── GLOSSARY.md             # 领域词汇表
```

---

## 相关文档

- [领域词汇表 (GLOSSARY.md)](./GLOSSARY.md)
- [ADR-0001：精简多节点集群模型为纯单机架构](./docs/adr/0001-standalone-single-node-architecture.md)
- [ADR-0002：采用纯 Go 嵌入式 SQLite 作为单机持久化存储](./docs/adr/0002-pure-go-sqlite-storage.md)
- [ADR-0003：采用 RESTful JSON API 与原生 WebSocket 替代原版通信协议](./docs/adr/0003-restful-api-and-native-websocket.md)
- [ADR-0004：采用 Go 原生内建插件与自举子命令实现分离式作业](./docs/adr/0004-native-go-plugins-and-self-detached-runner.md)

---

## 开源协议

本项目基于 [MIT License](https://opensource.org/licenses/MIT) 开源。
