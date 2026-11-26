# 0001. 精简多节点集群模型为纯单机架构

## Context

原版 Cronicle 基于 Node.js 设计，内建了多服务器集群、Master 选举与故障转移、UDP 局域网广播自动发现、Server Group 目标匹配以及跨节点负载均衡调度（Random、Round Robin、Multiplex、Stagger 等）。

本次重构目标为单文件部署、使用嵌入式单机数据库的 Go 命令行工具，主要服务于单机定时任务调度与本地自动化场景。

## Decision

新项目完全精简为纯单机架构：移除多节点通信、UDP 自动发现、主备故障转移、服务器管理（Servers）及服务器组（Server Groups）概念；同时在 Event 定义中彻底移除 `Target` 与多节点调度 `Algorithm` 字段，所有作业均在当前本机执行。

## Consequences

- 消除了分布式状态同步与网络分区的复杂度，单机进程内即可完成全部并发控制、队列管理与日志流式读取。
- 系统不再支持将单个调度中心扩展到多台远程 Worker 节点；若未来确实需要多机分发，需通过外部 API 或远程执行插件实现。
