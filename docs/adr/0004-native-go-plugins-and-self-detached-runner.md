# 0004. 采用 Go 原生内建插件与自举子命令实现分离式作业

## Context

原版 Cronicle 内置的 `Shell Script`、`HTTP Request`、`Test Plugin` 均以 Node.js 脚本（`bin/*.js`）实现；`Detached` 模式则依赖独立的 `bin/run-detached.js` 进程在主服务重启时保活子作业。Go 单文件发行模式下，目标运行环境不应要求预装 Node.js。

## Decision

1. 将三大内置插件能力原生内建于 Go 引擎中（`Shell Script` 在 Linux 默认调用 `/bin/sh`、在 Windows 默认使用 `cmd.exe` 执行 `.bat` 并注入 `chcp 65001` 防乱码，同时参数支持切换解释器；`HTTP Request` 与 `Test Plugin` 直接由 Go 原生执行），同时保留通过 stdin/stdout JSON Lines 协议调用外部任意可执行插件的能力。
2. `Detached` 模式通过自身可执行文件的隐藏子命令模式（自举 Runner）启动独立进程组执行子作业，并将状态与结果持久化到队列/运行目录，使主服务重启后可重新接管追踪。
3. 使用跨平台进程监控库（`gopsutil`）采集子进程树 CPU 与内存占用，统一支撑 Windows 与 Linux 下的资源超限中止逻辑。

## Consequences

- 最终构建产物真正零外部运行时依赖（无需 Node.js）。
- Windows 下批处理脚本与控制台编码问题通过显式 UTF-8 切换和服务端容错转码得以解决。
