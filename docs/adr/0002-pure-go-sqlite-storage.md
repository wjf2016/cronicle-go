# 0002. 采用纯 Go 嵌入式 SQLite 作为单机持久化存储

## Context

原版 Cronicle 使用 `pixl-server-storage` 在本地磁盘生成大量零散 JSON 文件与自定义分页索引列表。新项目需要单机数据库支撑结构化数据（Event、Category、Plugin、User、Session、API Key、Job 历史与事件统计），且必须支持在 Windows 与 Linux 平台无痛交叉编译为单个可执行文件。

## Decision

采用纯 Go 实现的嵌入式 SQLite 驱动（`github.com/ncruces/go-sqlite3` + 内嵌 WASM 运行时）作为唯一持久化数据库（单 `.db` 文件，配合 WAL 模式），不引入 CGO 依赖，采用全新关系型表结构而不直接读写原版 Node.js 项目的 `data/` 目录；同时将体积较大且需高频追加写入的 Job 控制台输出保留为独立 `.log` 磁盘文件。

## Considered Options

- **CGO 版 `mattn/go-sqlite3`**：性能成熟，但 Windows/Linux 交叉编译需要完整 C 工具链（MinGW/gcc），违背轻量单文件双端构建诉求。
- **嵌入式 KV `go.etcd.io/bbolt`**：零 CGO 且贴近原版 KV 模型，但对历史作业筛选、多维统计聚合与活动日志分页查询不够直观。

## Consequences

- `CGO_ENABLED=0` 即可直接完成 Windows 与 Linux 交叉编译，用户只需管理一个 `.db` 文件与 `logs/` 目录。
- 不直接兼容旧版 Node.js Cronicle 的文件存储格式。
