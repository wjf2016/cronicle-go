# Cronicle Go

基于 Go + Vite 8 + Vue 3 + Pinia + Axios + Element Plus + ECharts 完全重构的单机版 Cronicle 任务调度与执行平台，构建产物为**零外部运行时依赖的单个可执行文件**（支持 Windows 与 Linux）。

## 核心特性

- **单机零依赖**：纯 Go 嵌入式 SQLite (`github.com/ncruces/go-sqlite3`) 存储结构化数据，`embed.FS` 内嵌前端 SPA 静态资源，无需 Node.js 与 CGO。
- **跨平台 CLI 工具**：支持命令行参数与 `cronicle.yaml` / `config.json` 配置文件；监听网卡严格支持 `127.0.0.1`（仅本机）或 `0.0.0.0`（全部网卡）。
- **智能浏览器唤起**：Windows 启动服务后默认自动打开浏览器（可用 `--no-open` 关闭），Linux 默认不自动打开浏览器。
- **三大原生内置插件**：
  - `Shell Script`：Windows 默认 `cmd.exe`（`.bat`，自动切换 UTF-8 代码页并容错转码防乱码）且支持切换 PowerShell/sh/bash；Linux 默认 `/bin/sh` 并支持 Shebang。
  - `HTTP Request`：支持 GET/HEAD/POST/PUT/DELETE、占位符替换、重定向、跳过 SSL 校验与正则匹配。
  - `Test Plugin`：支持进度模拟、内存/CPU 压测、表格与 HTML 报告输出。
- **完整调度能力**：分钟级定时、Crontab 导入、今日 21:50 快捷按钮、Catch Up 补跑、Time Machine 事件时钟重置、并发与排队控制、失败重试、Chain Reaction 链式反应、Detached 跨重启分离作业、`gopsutil` 进程树 CPU/内存超限中止、Webhook 与现代 SMTP 通知、RBAC 权限与 API Key。

## 命令行参数

```text
cronicle [参数]
  -c, --config string     配置文件路径 (支持 .yaml / .yml / .json)
  -l, --listen string     监听网卡地址，仅支持 127.0.0.1 或 0.0.0.0
  -p, --port int          HTTP/HTTPS 监听端口 (默认 3012)
  -d, --data-dir string   数据目录路径
      --base-url string   外部访问基地址
      --tls-cert string   TLS 证书路径
      --tls-key string    TLS 私钥路径
      --no-open           启动后不自动打开浏览器
      --debug             启用调试日志
  -v, --version           显示版本信息
```

首次启动若未检测到配置文件，将在可执行文件同级目录自动生成默认 `cronicle.yaml`，并初始化默认管理员 `admin`（在终端打印随机初始密码）。

仓库内的 [`cronicle.example.yaml`](./cronicle.example.yaml) 为脱敏后的配置示例（`secret_key` 为占位符 `CHANGE_ME`，路径均为相对路径），可复制为 `cronicle.yaml` 后按需修改；真实的 `cronicle.yaml` 含密钥，已在 `.gitignore` 中忽略。

## 开发模式

1. 终端 1 启动前端（Vite 8 HMR 热更新，端口 `5173`，自动代理 `/api` 与 `/ws` 至 `3012`）：

```powershell
cd frontend
npm run dev
```

2. 终端 2 在根目录启动后端（`dev` 构建标签跳过前端嵌入，加速编译）：

```powershell
go run -tags dev ./cmd/cronicle --no-open --debug --data-dir ./dev_data
# 若已安装 air，可直接运行热重载：
air
```

浏览器访问 `http://localhost:5173`。

## 一键构建 (Windows & Linux)

```powershell
.\build.ps1
```

构建产物输出至 `dist/`：
- `dist/cronicle.exe` (Windows amd64)
- `dist/cronicle-linux-amd64` (Linux amd64)

详见 [领域词汇表](./GLOSSARY.md) 与 [架构决策记录](./docs/adr/)。
