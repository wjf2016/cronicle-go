# 0003. 采用 RESTful JSON API 与原生 WebSocket 替代原版通信协议

## Context

原版 Cronicle 前后端耦合较深，接口采用 `/api/app/<action>` RPC 风格，实时作业进度、活动任务状态及实时日志流依赖 `socket.io` 协议。本次重构采用 Go 后端 + Vite 8 / Vue 3 前后端分离架构，并通过 Go `embed.FS` 将前端产物内嵌至单个二进制文件中。

## Decision

重新设计语义清晰的 RESTful JSON API（`/api/v1/*`）承载完整业务逻辑，保留 Session Cookie/Bearer Token 与 `X-API-Key` 双重鉴权；同时将所有实时推送（全局状态快照、活动作业进度、实时日志流尾随）统一迁移至标准原生 WebSocket，不再兼容 `socket.io` 握手协议。

## Considered Options

- **100% 兼容 `/api/app/*` 与 Socket.IO**：可零修改接入原版外部脚本，但 Go 生态缺乏轻量可靠的现代 Socket.IO v4 全兼容实现，且不利于 Vue 3 + Axios 的工程化类型约束。

## Consequences

- 前后端协议简洁、无额外协议开销，浏览器原生 `WebSocket` 即可直接连接。
- 依赖原版 `/api/app/*` 路径的存量第三方自动化脚本需要按新版 RESTful 接口路径调整调用方式。
