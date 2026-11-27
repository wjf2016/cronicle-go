export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE';

export interface ApiParamDoc {
  name: string;
  in: 'path' | 'query' | 'body' | 'header';
  type: string;
  required: boolean;
  descZh: string;
  descEn: string;
}

export interface ApiEndpointDoc {
  id: string;
  group: 'events' | 'jobs' | 'system' | 'admin';
  method: HttpMethod;
  path: string;
  privilege: string;
  titleZh: string;
  titleEn: string;
  summaryZh: string;
  summaryEn: string;
  params?: ApiParamDoc[];
  requestBodyExample?: string;
  responseExample: string;
  notesZh?: string;
  notesEn?: string;
}

export const API_GROUPS: Array<{ id: ApiEndpointDoc['group']; labelZh: string; labelEn: string }> = [
  { id: 'events', labelZh: '事件与调度管理', labelEn: 'Events & Schedule' },
  { id: 'jobs', labelZh: '作业与日志', labelEn: 'Jobs & Logs' },
  { id: 'system', labelZh: '系统状态与鉴权', labelEn: 'System & Auth' },
  { id: 'admin', labelZh: '分类 / 插件 / 用户 / 密钥管理', labelEn: 'Admin Resources' },
];

export const API_ENDPOINTS: ApiEndpointDoc[] = [
  // --- Events & Schedule ---
  {
    id: 'list-events',
    group: 'events',
    method: 'GET',
    path: '/api/v1/events',
    privilege: 'none',
    titleZh: '获取事件列表',
    titleEn: 'List Events',
    summaryZh: '返回当前凭证可访问分类下的全部调度事件。',
    summaryEn: 'List all scheduled events in categories accessible to this API key.',
    responseExample: `{
  "code": 0,
  "rows": [
    {
      "id": "emwygla3u07",
      "title": "定时发送报告",
      "enabled": true,
      "category": "general",
      "plugin": "shellplug",
      "timezone": "Asia/Shanghai",
      "timing": { "hours": [9], "minutes": [0] },
      "params": { "script": "echo ok" },
      "max_children": 1,
      "timeout": 3600
    }
  ]
}`,
  },
  {
    id: 'get-event',
    group: 'events',
    method: 'GET',
    path: '/api/v1/events/{id}',
    privilege: 'none',
    titleZh: '获取事件详情',
    titleEn: 'Get Event Detail',
    summaryZh: '获取指定事件的完整配置、正在运行的作业列表及排队数量。',
    summaryEn: 'Fetch full configuration, active jobs, and queue count for a specific event.',
    params: [
      {
        name: 'id',
        in: 'path',
        type: 'string',
        required: true,
        descZh: '事件 ID',
        descEn: 'Event ID',
      },
    ],
    responseExample: `{
  "code": 0,
  "event": { "id": "emwygla3u07", "title": "定时发送报告", "enabled": true },
  "jobs": [],
  "queue": 0
}`,
  },
  {
    id: 'create-event',
    group: 'events',
    method: 'POST',
    path: '/api/v1/events',
    privilege: 'create_events',
    titleZh: '新建事件',
    titleEn: 'Create Event',
    summaryZh: '创建一个新的定时事件或按需执行事件，创建后自动初始化调度游标。',
    summaryEn: 'Create a new scheduled or on-demand event and initialize its scheduler cursor.',
    params: [
      { name: 'title', in: 'body', type: 'string', required: true, descZh: '事件名称', descEn: 'Event title' },
      { name: 'category', in: 'body', type: 'string', required: true, descZh: '所属分类 ID（如 general）', descEn: 'Category ID (e.g. general)' },
      { name: 'plugin', in: 'body', type: 'string', required: true, descZh: '执行插件 ID（如 shellplug / urlplug）', descEn: 'Plugin ID (e.g. shellplug / urlplug)' },
      { name: 'enabled', in: 'body', type: 'boolean', required: false, descZh: '是否启用自动调度', descEn: 'Whether event scheduling is enabled' },
      { name: 'timezone', in: 'body', type: 'string', required: false, descZh: '时区（如 Asia/Shanghai）', descEn: 'Timezone (e.g. Asia/Shanghai)' },
      { name: 'timing', in: 'body', type: 'object | null', required: false, descZh: '定时规则对象（null 表示按需执行，{} 表示每分钟）', descEn: 'Timing object (null = on demand, {} = every minute)' },
      { name: 'params', in: 'body', type: 'object', required: false, descZh: '传给插件的自定义参数字典', descEn: 'Plugin parameter map' },
    ],
    requestBodyExample: `{
  "title": "CI 自动构建",
  "enabled": true,
  "category": "general",
  "plugin": "shellplug",
  "timezone": "Asia/Shanghai",
  "timing": null,
  "params": {
    "interpreter": "auto",
    "script": "echo building..."
  },
  "max_children": 1,
  "timeout": 3600
}`,
    responseExample: `{
  "code": 0,
  "id": "e1a2b3c4d5",
  "event": { "id": "e1a2b3c4d5", "title": "CI 自动构建" }
}`,
  },
  {
    id: 'update-event',
    group: 'events',
    method: 'PUT',
    path: '/api/v1/events/{id}',
    privilege: 'edit_events',
    titleZh: '更新事件',
    titleEn: 'Update Event',
    summaryZh: '按字段局部更新事件配置；传 timing: null 可改为按需执行，传 abort_jobs: true 需额外具备 abort_events 权限。',
    summaryEn: 'Partially update an event. Pass timing: null for on-demand; abort_jobs: true also requires abort_events.',
    params: [
      { name: 'id', in: 'path', type: 'string', required: true, descZh: '事件 ID', descEn: 'Event ID' },
      { name: 'timing', in: 'body', type: 'object | null', required: false, descZh: '新的时间规则；传 null 切换为按需执行', descEn: 'New timing rule or null for on-demand' },
      { name: 'reset_cursor', in: 'body', type: 'integer', required: false, descZh: 'Unix 秒级时间戳，重设该事件调度游标（时间机器）', descEn: 'Unix seconds to reset event scheduler cursor' },
      { name: 'abort_jobs', in: 'body', type: 'boolean', required: false, descZh: '禁用事件时是否同时中止运行中的非分离作业', descEn: 'Abort active non-detached jobs when disabling event' },
    ],
    requestBodyExample: `{
  "enabled": false,
  "abort_jobs": true
}`,
    responseExample: `{
  "code": 0,
  "event": { "id": "emwygla3u07", "enabled": false }
}`,
  },
  {
    id: 'delete-event',
    group: 'events',
    method: 'DELETE',
    path: '/api/v1/events/{id}',
    privilege: 'delete_events',
    titleZh: '删除事件',
    titleEn: 'Delete Event',
    summaryZh: '永久删除事件并清空其排队队列；若该事件存在正在运行的作业会返回 409 冲突。',
    summaryEn: 'Delete an event and flush its queue. Returns 409 Conflict if any job is active.',
    params: [{ name: 'id', in: 'path', type: 'string', required: true, descZh: '事件 ID', descEn: 'Event ID' }],
    responseExample: `{
  "code": 0
}`,
  },
  {
    id: 'run-event',
    group: 'events',
    method: 'POST',
    path: '/api/v1/events/{id}/run',
    privilege: 'run_events',
    titleZh: '立即运行事件（支持临时参数覆盖）',
    titleEn: 'Run Event Now (with Overrides)',
    summaryZh: '立即触发指定事件执行；未达到并发上限时直接启动作业并返回 ids，否则在开启 Queue 时入队等待。支持本次运行的临时覆盖参数（不修改数据库保存的事件配置）。',
    summaryEn: 'Launch an event immediately (or queue it when concurrency is full and Queue is enabled). Supports per-run temporary overrides without mutating saved event config.',
    params: [
      { name: 'id', in: 'path', type: 'string', required: true, descZh: '事件 ID', descEn: 'Event ID' },
      { name: 'now', in: 'body', type: 'integer', required: false, descZh: '可选运行基准 Unix 时间戳（默认当前时间）', descEn: 'Optional Unix timestamp for the run' },
      { name: 'params', in: 'body', type: 'object', required: false, descZh: '覆盖插件参数，如 {"branch":"main"}', descEn: 'Override plugin parameters' },
      { name: 'timeout', in: 'body', type: 'integer', required: false, descZh: '覆盖本次超时秒数（>=0）', descEn: 'Override timeout seconds (>=0)' },
      { name: 'retries', in: 'body', type: 'integer', required: false, descZh: '覆盖失败重试次数及 retry_delay 重试间隔', descEn: 'Override retries & retry_delay' },
      { name: 'notes', in: 'body', type: 'string', required: false, descZh: '覆盖本次作业备注说明', descEn: 'Override job notes' },
    ],
    requestBodyExample: `{
  "params": {
    "branch": "main",
    "force": 1
  },
  "timeout": 1800,
  "notes": "Triggered by CI pipeline"
}`,
    responseExample: `{
  "code": 0,
  "ids": ["jmwygpska01"],
  "queue": 0
}`,
    notesZh: '若作业进入排队，ids 为空数组 []，queue 表示当前队列长度。',
    notesEn: 'When queued instead of launched immediately, ids is [] and queue shows the current queue length.',
  },
  {
    id: 'flush-event-queue',
    group: 'events',
    method: 'POST',
    path: '/api/v1/events/{id}/flush-queue',
    privilege: 'abort_events',
    titleZh: '清空事件排队队列',
    titleEn: 'Flush Event Queue',
    summaryZh: '清空指定事件所有尚未启动的排队作业请求。',
    summaryEn: 'Discard all pending queued runs for a specific event.',
    params: [{ name: 'id', in: 'path', type: 'string', required: true, descZh: '事件 ID', descEn: 'Event ID' }],
    responseExample: `{
  "code": 0
}`,
  },
  {
    id: 'event-history',
    group: 'events',
    method: 'GET',
    path: '/api/v1/events/{id}/history',
    privilege: 'none',
    titleZh: '查询指定事件执行历史',
    titleEn: 'Get Event Job History',
    summaryZh: '分页获取指定事件的已完成作业记录。',
    summaryEn: 'Fetch paginated completed jobs for a given event.',
    params: [
      { name: 'id', in: 'path', type: 'string', required: true, descZh: '事件 ID', descEn: 'Event ID' },
      { name: 'offset', in: 'query', type: 'integer', required: false, descZh: '偏移量（默认 0）', descEn: 'Offset (default 0)' },
      { name: 'limit', in: 'query', type: 'integer', required: false, descZh: '每页条数（默认 50）', descEn: 'Page size (default 50)' },
    ],
    responseExample: `{
  "code": 0,
  "rows": [],
  "total": 0
}`,
  },
  {
    id: 'parse-crontab',
    group: 'events',
    method: 'POST',
    path: '/api/v1/crontab/parse',
    privilege: 'none',
    titleZh: '解析 Crontab 表达式',
    titleEn: 'Parse Crontab Expression',
    summaryZh: '将 5 段标准 Crontab 表达式转换为 Cronicle Timing 对象。',
    summaryEn: 'Convert a 5-field crontab expression into a Cronicle Timing object.',
    params: [
      { name: 'expression', in: 'body', type: 'string', required: true, descZh: '5 段 Crontab 表达式，如 "*/15 * * * *"', descEn: '5-field crontab expression' },
    ],
    requestBodyExample: `{
  "expression": "30 9 * * 1-5"
}`,
    responseExample: `{
  "code": 0,
  "timing": {
    "minutes": [30],
    "hours": [9],
    "weekdays": [1, 2, 3, 4, 5]
  }
}`,
  },

  // --- Jobs & Logs ---
  {
    id: 'list-active-jobs',
    group: 'jobs',
    method: 'GET',
    path: '/api/v1/jobs/active',
    privilege: 'none',
    titleZh: '获取运行中作业列表',
    titleEn: 'List Active Jobs',
    summaryZh: '获取当前正在运行或等待重试（pending）的作业状态字典（key 为作业 ID）。',
    summaryEn: 'Return map of currently running or retry-pending jobs keyed by job ID.',
    responseExample: `{
  "code": 0,
  "jobs": {
    "jmwygpska01": {
      "id": "jmwygpska01",
      "event": "emwygla3u07",
      "event_title": "定时发送报告",
      "progress": 0.5,
      "elapsed": 12.4
    }
  }
}`,
  },
  {
    id: 'list-job-history',
    group: 'jobs',
    method: 'GET',
    path: '/api/v1/jobs/history',
    privilege: 'none',
    titleZh: '查询全局作业历史',
    titleEn: 'List Job History',
    summaryZh: '分页查询全站作业执行历史，可选按 event_id 过滤。',
    summaryEn: 'List completed jobs across all accessible categories with optional event_id filter.',
    params: [
      { name: 'event_id', in: 'query', type: 'string', required: false, descZh: '可选：按事件 ID 筛选', descEn: 'Optional event ID filter' },
      { name: 'offset', in: 'query', type: 'integer', required: false, descZh: '偏移量（默认 0）', descEn: 'Offset (default 0)' },
      { name: 'limit', in: 'query', type: 'integer', required: false, descZh: '每页条数（默认 25）', descEn: 'Page size (default 25)' },
    ],
    responseExample: `{
  "code": 0,
  "rows": [],
  "total": 12
}`,
  },
  {
    id: 'get-job',
    group: 'jobs',
    method: 'GET',
    path: '/api/v1/jobs/{id}',
    privilege: 'none',
    titleZh: '获取作业详情',
    titleEn: 'Get Job Detail',
    summaryZh: '获取运行中或已归档作业的完整详情（含资源采样、性能拆解、HTML/表格报告）以及日志签名 token。',
    summaryEn: 'Fetch full details of an active or archived job along with a signed log access token.',
    params: [{ name: 'id', in: 'path', type: 'string', required: true, descZh: '作业 ID', descEn: 'Job ID' }],
    responseExample: `{
  "code": 0,
  "job": {
    "id": "jmwygpska01",
    "complete": true,
    "code": 0,
    "elapsed": 4.83,
    "description": "Done"
  },
  "token": "<signed-log-token>"
}`,
  },
  {
    id: 'update-job',
    group: 'jobs',
    method: 'PUT',
    path: '/api/v1/jobs/{id}',
    privilege: 'edit_events',
    titleZh: '更新运行中作业状态',
    titleEn: 'Update Running Job',
    summaryZh: '在作业执行期间动态更新其进度（0~1）、标签或临时通知邮箱。',
    summaryEn: 'Update progress (0..1), label, or notification recipients of a currently running job.',
    params: [
      { name: 'id', in: 'path', type: 'string', required: true, descZh: '运行中作业 ID', descEn: 'Active job ID' },
      { name: 'progress', in: 'body', type: 'number', required: false, descZh: '进度（0.0 ~ 1.0）', descEn: 'Progress between 0.0 and 1.0' },
      { name: 'label', in: 'body', type: 'string', required: false, descZh: '自定义状态标签', descEn: 'Custom job label' },
      { name: 'notify_success', in: 'body', type: 'string', required: false, descZh: '覆盖成功通知邮箱', descEn: 'Override success email' },
      { name: 'notify_fail', in: 'body', type: 'string', required: false, descZh: '覆盖失败通知邮箱', descEn: 'Override failure email' },
    ],
    requestBodyExample: `{
  "progress": 0.75,
  "label": "Uploading artifacts"
}`,
    responseExample: `{
  "code": 0
}`,
  },
  {
    id: 'abort-job',
    group: 'jobs',
    method: 'POST',
    path: '/api/v1/jobs/{id}/abort',
    privilege: 'abort_events',
    titleZh: '中止运行中作业',
    titleEn: 'Abort Running Job',
    summaryZh: '强制终止正在执行的作业及其子进程树。',
    summaryEn: 'Forcefully terminate a running job and its child process tree.',
    params: [{ name: 'id', in: 'path', type: 'string', required: true, descZh: '作业 ID', descEn: 'Job ID' }],
    responseExample: `{
  "code": 0
}`,
  },
  {
    id: 'get-job-log',
    group: 'jobs',
    method: 'GET',
    path: '/api/v1/jobs/{id}/log',
    privilege: 'none',
    titleZh: '查看或下载作业日志',
    titleEn: 'Get or Download Job Log',
    summaryZh: '以 text/plain 返回指定作业的完整执行日志；传入 ?download=1 将以附件下载。',
    summaryEn: 'Retrieve job output log as text/plain; append ?download=1 to force file download.',
    params: [
      { name: 'id', in: 'path', type: 'string', required: true, descZh: '作业 ID', descEn: 'Job ID' },
      { name: 'download', in: 'query', type: 'string', required: false, descZh: '传 1 时以附件形式下载', descEn: 'Pass 1 to download as attachment' },
      { name: 't', in: 'query', type: 'string', required: false, descZh: '可选日志签名令牌（未传则校验 API Key）', descEn: 'Optional signed log token' },
    ],
    responseExample: `# Job ID: jmwygpska01
# Event Title: 定时发送报告
# Started: 2026-11-27 12:09:32 CST
...
# End of log.`,
  },
  {
    id: 'delete-job',
    group: 'jobs',
    method: 'DELETE',
    path: '/api/v1/jobs/{id}',
    privilege: 'admin',
    titleZh: '删除历史作业记录',
    titleEn: 'Delete Job Record',
    summaryZh: '删除指定的已完成历史作业记录及其日志文件。',
    summaryEn: 'Delete a completed job record and its log file from storage.',
    params: [{ name: 'id', in: 'path', type: 'string', required: true, descZh: '作业 ID', descEn: 'Job ID' }],
    responseExample: `{
  "code": 0
}`,
  },

  // --- System & Auth ---
  {
    id: 'get-state',
    group: 'system',
    method: 'GET',
    path: '/api/v1/system/state',
    privilege: 'none',
    titleZh: '获取调度器状态',
    titleEn: 'Get Scheduler State',
    summaryZh: '查询全局调度器是否开启、今日完成/失败统计与各事件时间游标。',
    summaryEn: 'Retrieve global scheduler enabled status, daily stats, and event cursors.',
    responseExample: `{
  "code": 0,
  "state": {
    "enabled": true,
    "stats": { "stats_day": "2026-11-27", "jobs_completed": 9, "jobs_failed": 1 }
  }
}`,
  },
  {
    id: 'update-state',
    group: 'system',
    method: 'PUT',
    path: '/api/v1/system/state',
    privilege: 'state_update',
    titleZh: '开启或暂停全局调度器',
    titleEn: 'Toggle Global Scheduler',
    summaryZh: '全局开启或暂停定时任务自动触发；关闭后仍可手动运行事件。',
    summaryEn: 'Enable or pause automatic cron triggering globally without blocking manual runs.',
    params: [
      { name: 'enabled', in: 'body', type: 'boolean', required: true, descZh: 'true 开启调度，false 暂停调度', descEn: 'true to enable, false to pause' },
    ],
    requestBodyExample: `{
  "enabled": true
}`,
    responseExample: `{
  "code": 0,
  "state": { "enabled": true }
}`,
  },
  {
    id: 'system-status',
    group: 'system',
    method: 'GET',
    path: '/api/v1/system/status',
    privilege: 'none',
    titleZh: '获取进程与系统指标',
    titleEn: 'Get System Metrics',
    summaryZh: '获取调度器所在主机名、系统架构、进程 PID、运行时长及当前 CPU / 内存占用。',
    summaryEn: 'Retrieve host details, PID, uptime, CPU percentage, and memory usage.',
    responseExample: `{
  "code": 0,
  "metrics": {
    "hostname": "afu-pc",
    "os": "windows",
    "arch": "amd64",
    "uptime": 9620,
    "cpu_percent": 2.4,
    "mem_bytes": 17367040
  }
}`,
  },
  {
    id: 'auth-me',
    group: 'system',
    method: 'GET',
    path: '/api/v1/auth/me',
    privilege: 'none',
    titleZh: '验证 API 密钥并获取全量快照',
    titleEn: 'Verify Key & Get Bootstrap Snapshot',
    summaryZh: '验证当前 API 密钥是否有效，并一次性返回分类、插件、事件、活动作业与队列快照。',
    summaryEn: 'Verify the API key and fetch full bootstrap snapshot (categories, plugins, events, active jobs).',
    responseExample: `{
  "code": 0,
  "session_id": "",
  "user": null,
  "bootstrap": {
    "hostname": "afu-pc",
    "state": { "enabled": true },
    "categories": [],
    "plugins": [],
    "schedule": []
  }
}`,
  },
  {
    id: 'system-activity',
    group: 'system',
    method: 'GET',
    path: '/api/v1/system/activity',
    privilege: 'admin',
    titleZh: '查询系统审计活动日志',
    titleEn: 'List System Activity Log',
    summaryZh: '分页查看包括 API 密钥与用户在内的一切后台操作审计记录。',
    summaryEn: 'List paginated system audit log entries for all user and API key actions.',
    params: [
      { name: 'offset', in: 'query', type: 'integer', required: false, descZh: '偏移量（默认 0）', descEn: 'Offset (default 0)' },
      { name: 'limit', in: 'query', type: 'integer', required: false, descZh: '每页条数（默认 50）', descEn: 'Page size (default 50)' },
    ],
    responseExample: `{
  "code": 0,
  "rows": [],
  "total": 40
}`,
  },
  {
    id: 'health',
    group: 'system',
    method: 'GET',
    path: '/api/v1/health',
    privilege: 'public',
    titleZh: '健康检查',
    titleEn: 'Health Check',
    summaryZh: '公开探活接口（无需认证，也可携带 API Key 请求），用于网关或监控探针。',
    summaryEn: 'Public liveness check endpoint (no auth required) for health probes.',
    responseExample: `{
  "code": 0,
  "status": "ok"
}`,
  },

  // --- Admin Resources ---
  {
    id: 'list-categories',
    group: 'admin',
    method: 'GET',
    path: '/api/v1/categories',
    privilege: 'none',
    titleZh: '获取分类列表',
    titleEn: 'List Categories',
    summaryZh: '获取全部任务分类及其默认并发与资源限制配置。',
    summaryEn: 'List all categories and their default concurrency/resource settings.',
    responseExample: `{
  "code": 0,
  "rows": [{ "id": "general", "title": "General", "enabled": true, "max_children": 0 }]
}`,
  },
  {
    id: 'manage-categories',
    group: 'admin',
    method: 'POST',
    path: '/api/v1/categories',
    privilege: 'admin',
    titleZh: '新建 / 编辑 / 删除分类',
    titleEn: 'Create / Update / Delete Category',
    summaryZh: '管理员 API 密钥可通过 POST /api/v1/categories、PUT /api/v1/categories/{id}、DELETE /api/v1/categories/{id} 管理分类。',
    summaryEn: 'Admin API keys can manage categories via POST /api/v1/categories, PUT/DELETE /api/v1/categories/{id}.',
    params: [
      { name: 'title', in: 'body', type: 'string', required: true, descZh: '分类标题（新建必填）', descEn: 'Category title (required on create)' },
      { name: 'enabled', in: 'body', type: 'boolean', required: false, descZh: '是否启用', descEn: 'Enabled state' },
      { name: 'max_children', in: 'body', type: 'integer', required: false, descZh: '最大并发数（0 为不限）', descEn: 'Max concurrency (0 = unlimited)' },
    ],
    requestBodyExample: `{
  "title": "数据处理",
  "description": "ETL 与汇总脚本",
  "enabled": true,
  "max_children": 5
}`,
    responseExample: `{
  "code": 0,
  "id": "cat001",
  "category": { "id": "cat001", "title": "数据处理" }
}`,
  },
  {
    id: 'list-plugins',
    group: 'admin',
    method: 'GET',
    path: '/api/v1/plugins',
    privilege: 'none',
    titleZh: '获取插件列表',
    titleEn: 'List Plugins',
    summaryZh: '获取全部内置与自定义插件定义及参数模板。',
    summaryEn: 'List all builtin and custom plugins with parameter schemas.',
    responseExample: `{
  "code": 0,
  "rows": [{ "id": "shellplug", "title": "Shell Script", "enabled": true, "builtin": true }]
}`,
  },
  {
    id: 'manage-plugins',
    group: 'admin',
    method: 'POST',
    path: '/api/v1/plugins',
    privilege: 'admin',
    titleZh: '新建 / 编辑 / 删除插件',
    titleEn: 'Create / Update / Delete Plugin',
    summaryZh: '管理员 API 密钥可通过 POST /api/v1/plugins、PUT /api/v1/plugins/{id}、DELETE /api/v1/plugins/{id} 管理自定义插件。',
    summaryEn: 'Admin API keys can manage custom plugins via POST /api/v1/plugins and PUT/DELETE /api/v1/plugins/{id}.',
    params: [
      { name: 'title', in: 'body', type: 'string', required: true, descZh: '插件名称（新建必填）', descEn: 'Plugin title' },
      { name: 'command', in: 'body', type: 'string', required: true, descZh: '可执行命令或脚本路径（新建必填）', descEn: 'Command or script path' },
      { name: 'params', in: 'body', type: 'array', required: false, descZh: '插件参数定义数组', descEn: 'Parameter definition array' },
    ],
    requestBodyExample: `{
  "title": "My Custom Script",
  "enabled": true,
  "command": "/opt/scripts/worker.js",
  "params": []
}`,
    responseExample: `{
  "code": 0,
  "id": "p12345",
  "plugin": { "id": "p12345", "title": "My Custom Script" }
}`,
  },
  {
    id: 'manage-users',
    group: 'admin',
    method: 'GET',
    path: '/api/v1/users',
    privilege: 'admin',
    titleZh: '用户管理（列表 / 增删改）',
    titleEn: 'Manage Users (CRUD)',
    summaryZh: '管理员 API 密钥可调用 GET /api/v1/users、POST /api/v1/users、PUT/DELETE /api/v1/users/{username}。注：PUT/DELETE /api/v1/account 仅支持人类登录 Session，不可使用 API 密钥调用。',
    summaryEn: 'Admin API keys can access GET/POST /api/v1/users and PUT/DELETE /api/v1/users/{username}. Note: /api/v1/account requires a user session and rejects API keys.',
    responseExample: `{
  "code": 0,
  "rows": [{ "username": "admin", "email": "admin@localhost", "active": true }]
}`,
  },
  {
    id: 'manage-api-keys',
    group: 'admin',
    method: 'GET',
    path: '/api/v1/api-keys',
    privilege: 'admin',
    titleZh: 'API 密钥管理（列表 / 增删改）',
    titleEn: 'Manage API Keys (CRUD)',
    summaryZh: '具备管理员权限的主体可调用 GET/POST /api/v1/api-keys 与 PUT/DELETE /api/v1/api-keys/{id} 管理 API 密钥。',
    summaryEn: 'Admin principals can manage API keys via GET/POST /api/v1/api-keys and PUT/DELETE /api/v1/api-keys/{id}.',
    responseExample: `{
  "code": 0,
  "rows": []
}`,
  },
];
