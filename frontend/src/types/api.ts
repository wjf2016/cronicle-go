export interface User {
  username: string;
  full_name: string;
  email: string;
  active: boolean;
  privileges: Record<string, number>;
  created: number;
  modified: number;
}

export interface APIKey {
  id: string;
  key: string;
  title: string;
  description: string;
  active: boolean;
  privileges: Record<string, number>;
  username: string;
  created: number;
  modified: number;
}

export interface Category {
  id: string;
  title: string;
  description: string;
  enabled: boolean;
  max_children: number;
  notify_success: string;
  notify_fail: string;
  web_hook: string;
  cpu_limit: number;
  cpu_sustain: number;
  memory_limit: number;
  memory_sustain: number;
  log_max_size: number;
  color: string;
  created: number;
  modified: number;
}

export interface PluginParam {
  id: string;
  type: 'text' | 'textarea' | 'checkbox' | 'hidden' | 'select';
  title: string;
  value: string | number | boolean;
  size?: number;
  rows?: number;
  items?: string[];
}

export interface Plugin {
  id: string;
  title: string;
  enabled: boolean;
  command: string;
  builtin: boolean;
  params: PluginParam[];
  cwd?: string;
  uid?: string;
  gid?: string;
  created: number;
  modified: number;
}

export interface Timing {
  years?: number[];
  months?: number[];
  days?: number[];
  weekdays?: number[];
  hours?: number[];
  minutes?: number[];
}

export interface EventItem {
  id: string;
  title: string;
  enabled: boolean;
  category: string;
  plugin: string;
  timezone: string;
  timing?: Timing | null;
  params: Record<string, unknown>;
  max_children: number;
  timeout: number;
  retries: number;
  retry_delay: number;
  catch_up: boolean;
  detached: boolean;
  queue: boolean;
  queue_max: number;
  chain: string;
  chain_error: string;
  notify_success: string;
  notify_fail: string;
  web_hook: string;
  cpu_limit: number;
  cpu_sustain: number;
  memory_limit: number;
  memory_sustain: number;
  log_max_size: number;
  notes: string;
  username?: string;
  created: number;
  modified: number;
}

export interface ResourceMetric {
  current: number;
  min: number;
  max: number;
  total: number;
  count: number;
}

export interface JobTableReport {
  title: string;
  header: string[];
  rows: Array<Array<string | number | boolean>>;
  caption?: string;
}

export interface JobHTMLReport {
  title: string;
  content: string;
  caption?: string;
}

export interface Job {
  id: string;
  event: string;
  event_title: string;
  category: string;
  category_title: string;
  plugin: string;
  plugin_title: string;
  command: string;
  hostname: string;
  pid: number;
  detached: boolean;
  now: number;
  time_start: number;
  time_end: number;
  elapsed: number;
  progress: number;
  complete: boolean;
  code: number;
  description: string;
  abort_reason?: string;
  log_file_size: number;
  perf?: Record<string, number> | string;
  table?: JobTableReport;
  html?: JobHTMLReport;
  cpu: ResourceMetric;
  mem: ResourceMetric;
  source: string;
  label?: string;
  notes?: string;
  pending?: boolean;
}

export interface JobSummary {
  id: string;
  code: number;
  event: string;
  event_title: string;
  category: string;
  category_title: string;
  plugin: string;
  plugin_title: string;
  hostname: string;
  time_start: number;
  elapsed: number;
  perf?: Record<string, number> | string;
  cpu: ResourceMetric;
  mem: ResourceMetric;
  log_file_size: number;
  description?: string;
  label?: string;
  epoch: number;
}

export interface Activity {
  id: number;
  action: string;
  epoch: number;
  username?: string;
  api_key?: string;
  api_title?: string;
  ip?: string;
  description?: string;
  data?: Record<string, unknown>;
}

export interface DailyStats {
  jobs_completed: number;
  jobs_failed: number;
  emails_sent: number;
  total_elapsed: number;
  total_log_size: number;
  stats_day: string;
}

export interface SchedulerState {
  enabled: boolean;
  cursors: Record<string, number>;
  stats: DailyStats;
  job_codes: Record<string, number>;
}

export interface SystemMetrics {
  hostname: string;
  os?: string;
  arch?: string;
  go_version?: string;
  pid?: number;
  uptime: number;
  cpu_percent: number;
  mem_bytes: number;
}

export interface AppConfig {
  name: string;
  free_accounts: boolean;
  allow_password_recovery: boolean;
  job_memory_max: number;
  default_privileges: Record<string, number>;
  privilege_list: Array<{ id: string; title: string }>;
}

export interface BootstrapPayload {
  epoch: number;
  hostname: string;
  state: SchedulerState;
  categories: Category[];
  plugins: Plugin[];
  schedule: EventItem[];
  active_jobs: Record<string, Job>;
  event_queue: Record<string, number>;
}
