# Cronicle 领域词汇表

本系统是一个单机版定时任务调度与作业执行平台，负责管理周期性事件定义、按计划或手动触发作业执行、监控运行时资源并留存执行历史与审计记录。

## Language

**Event（事件）**:
带有触发时间规则、分类归属、插件引用与执行限制的可调度任务模板。
_Avoid_: Cron Job, Task Definition, Schedule Item

**Job（作业）**:
Event 的单次具体运行实例，拥有独立的执行状态、运行时指标、控制台输出与最终结果。
_Avoid_: Task Run, Execution, Instance

**Category（分类）**:
用于归组 Event 并提供默认并发上限、默认通知策略与默认资源限制的业务单元。
_Avoid_: Folder, Tag, Namespace

**Plugin（插件）**:
封装具体工作负载执行方式的可复用执行器及其参数表单结构定义。
_Avoid_: Runner, Executor, Adapter

**Timing（时间规则）**:
描述 Event 何时自动触发的日历与分钟级时间条件集合。
_Avoid_: Cron Expression, Schedule Rule

**Schedule（调度器）**:
按分钟推进时间游标并决定是否自动拉起到期 Event 的核心运行组件及其全局启停开关。
_Avoid_: Ticker, Poller, Cron Daemon

**Event Queue（事件队列）**:
当某个 Event 达到并发上限且允许排队时，暂存待执行请求的先进先出缓冲池。
_Avoid_: Backlog, Pending List

**Chain Reaction（链式反应）**:
当前置 Job 成功或失败结束后，自动触发指定下游 Event 并传递上下文参数的编排机制。
_Avoid_: Workflow, Pipeline, Hook

**Time Machine（时间机器）**:
将指定 Event 的调度基准时钟重置到自定义日期时间，以从该时间点重放或补跑调度的控制能力。
_Avoid_: Backfill, Replay Clock

**Catch Up（错峰补跑 / 追赶模式）**:
在调度器停机或禁用期间错过的到期调度，在恢复运行后按顺序逐分钟补齐执行的特性。
_Avoid_: Recovery Run, Missed Run

**Detached Job（分离式作业）**:
独立于主调度进程生命周期之外运行的 Job，即使调度服务重启仍继续执行并在恢复后回传最终状态。
_Avoid_: Background Task, Daemon Job

**API Key（访问密钥）**:
授予外部调用方按指定权限范围访问系统能力的非交互式凭证。
_Avoid_: Token, Secret, App Credential

**Activity Log（活动日志）**:
记录用户操作、配置变更、调度启停与作业关键生命周期事件的审计流水。
_Avoid_: Audit Trail, System Log, Event Log
