import { defineStore } from 'pinia';
import { api } from '../api/client';
import { detectInitialLocale, type AppLocale } from '../i18n';
import type {
  AppConfig,
  BootstrapPayload,
  Category,
  EventItem,
  Job,
  Plugin,
  SchedulerState,
  SystemMetrics,
  User,
} from '../types/api';

interface AppState {
  initialized: boolean;
  config: AppConfig | null;
  version: string;
  hostname: string;
  user: User | null;
  sessionId: string;
  state: SchedulerState;
  categories: Category[];
  plugins: Plugin[];
  schedule: EventItem[];
  activeJobs: Record<string, Job>;
  eventQueue: Record<string, number>;
  systemMetrics: SystemMetrics;
  wsConnected: boolean;
  ws: WebSocket | null;
  wsReconnectTimer: number | null;
  logSubscribers: Record<string, Set<(chunk: string) => void>>;
  lastCompletedJob: { id: string; seq: number } | null;
  eventCopyDraft: Partial<EventItem> | null;
  locale: AppLocale;
  theme: 'light' | 'dark' | 'auto';
}

export const useAppStore = defineStore('app', {
  state: (): AppState => ({
    initialized: false,
    config: null,
    version: '',
    hostname: '',
    user: null,
    sessionId: localStorage.getItem('cronicle_session_id') || '',
    state: {
      enabled: true,
      cursors: {},
      stats: {
        jobs_completed: 0,
        jobs_failed: 0,
        emails_sent: 0,
        total_elapsed: 0,
        total_log_size: 0,
        stats_day: '',
      },
      job_codes: {},
    },
    categories: [],
    plugins: [],
    schedule: [],
    activeJobs: {},
    eventQueue: {},
    systemMetrics: {
      hostname: '',
      uptime: 0,
      cpu_percent: 0,
      mem_bytes: 0,
    },
    wsConnected: false,
    ws: null,
    wsReconnectTimer: null,
    logSubscribers: {},
    lastCompletedJob: null,
    eventCopyDraft: null,
    locale: detectInitialLocale(),
    theme: (localStorage.getItem('cronicle_theme') as 'light' | 'dark' | 'auto') || 'auto',
  }),

  getters: {
    isLoggedIn: (s) => Boolean(s.user),
    isAdmin: (s) => Boolean(s.user && s.user.privileges && s.user.privileges.admin === 1),
    hasPrivilege: (s) => (priv: string) => {
      if (!s.user || !s.user.privileges) return false;
      if (s.user.privileges.admin === 1) return true;
      return s.user.privileges[priv] === 1;
    },
  },

  actions: {
    applyTheme() {
      const root = document.documentElement;
      const prefersDark =
        window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
      const isDark = this.theme === 'dark' || (this.theme === 'auto' && prefersDark);
      root.classList.toggle('dark', isDark);
      root.dataset.theme = this.theme;
    },

    setTheme(theme: 'light' | 'dark' | 'auto') {
      this.theme = theme;
      localStorage.setItem('cronicle_theme', theme);
      this.applyTheme();
    },

    setLocale(locale: 'zh-CN' | 'en') {
      this.locale = locale;
      localStorage.setItem('cronicle_locale', locale);
    },

    setEventCopyDraft(draft: Partial<EventItem> | null) {
      this.eventCopyDraft = draft;
    },

    consumeEventCopyDraft(): Partial<EventItem> | null {
      const draft = this.eventCopyDraft;
      this.eventCopyDraft = null;
      return draft;
    },

    async init() {
      this.applyTheme();
      if (window.matchMedia) {
        const mq = window.matchMedia('(prefers-color-scheme: dark)');
        mq.addEventListener('change', () => {
          if (this.theme === 'auto') this.applyTheme();
        });
      }

      try {
        const cfgResp = await api.getAppConfig();
        this.config = cfgResp.config;
        this.version = cfgResp.version;
        this.hostname = cfgResp.hostname;
      } catch {
        // 忽略配置拉取失败，由页面兜底提示
      }

      try {
        const me = await api.me();
        this.user = me.user;
        if (me.session_id) {
          this.sessionId = me.session_id;
          localStorage.setItem('cronicle_session_id', me.session_id);
        }
        this.applyBootstrap(me.bootstrap);
        this.connectWS();
      } catch {
        this.user = null;
      } finally {
        this.initialized = true;
      }
    },

    applyBootstrap(boot: BootstrapPayload) {
      if (!boot) return;
      this.hostname = boot.hostname || this.hostname;
      if (boot.state) this.state = boot.state;
      if (boot.categories) this.categories = boot.categories;
      if (boot.plugins) this.plugins = boot.plugins;
      if (boot.schedule) this.schedule = boot.schedule;
      if (boot.active_jobs) this.activeJobs = boot.active_jobs;
      if (boot.event_queue) this.eventQueue = boot.event_queue;
    },

    async login(username: string, password: string) {
      const resp = await api.login(username, password);
      this.user = resp.user;
      this.sessionId = resp.session_id;
      localStorage.setItem('cronicle_session_id', resp.session_id);
      this.applyBootstrap(resp.bootstrap);
      this.connectWS();
    },

    async logout() {
      try {
        await api.logout();
      } catch {
        // ignore
      }
      this.disconnectWS();
      this.user = null;
      this.sessionId = '';
      localStorage.removeItem('cronicle_session_id');
    },

    async refreshAll() {
      const me = await api.me();
      this.user = me.user;
      this.applyBootstrap(me.bootstrap);
    },

    connectWS() {
      if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
        return;
      }
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const tokenQuery = this.sessionId ? '?session_id=' + encodeURIComponent(this.sessionId) : '';
      const url = proto + '//' + window.location.host + '/ws' + tokenQuery;

      const ws = new WebSocket(url);
      this.ws = ws;

      ws.onopen = () => {
        this.wsConnected = true;
        // 如果已有订阅实时日志的 job，断线重连后自动恢复订阅
        const watchedIds = Object.keys(this.logSubscribers);
        if (watchedIds.length > 0) {
          ws.send(JSON.stringify({ type: 'watch_job', job_id: watchedIds[0] }));
        }
      };

      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === 'tick' && msg.data) {
            if (msg.data.active_jobs) this.activeJobs = msg.data.active_jobs;
            if (msg.data.event_queue) this.eventQueue = msg.data.event_queue;
            if (msg.data.state) this.state = msg.data.state;
            if (msg.data.system) this.systemMetrics = msg.data.system;
          } else if (msg.type === 'state_update' && msg.data && msg.data.state) {
            this.state = msg.data.state;
          } else if (msg.type === 'queue_update' && msg.data && msg.data.event_queue) {
            this.eventQueue = msg.data.event_queue;
          } else if (msg.type === 'data_update' && msg.data) {
            if (msg.data.schedule) this.schedule = msg.data.schedule;
            if (msg.data.categories) this.categories = msg.data.categories;
            if (msg.data.plugins) this.plugins = msg.data.plugins;
          } else if (msg.type === 'job_complete' && msg.data) {
            if (msg.data.state) this.state = msg.data.state;
            if (msg.data.job && msg.data.job.id) {
              const nextActive = Object.assign({}, this.activeJobs);
              delete nextActive[msg.data.job.id];
              this.activeJobs = nextActive;
              const prevSeq = this.lastCompletedJob ? this.lastCompletedJob.seq : 0;
              this.lastCompletedJob = { id: msg.data.job.id, seq: prevSeq + 1 };
            }
          } else if (msg.type === 'job_log' && msg.job_id) {
            const subs = this.logSubscribers[msg.job_id];
            if (subs) {
              subs.forEach((cb) => cb(msg.chunk || ''));
            }
          }
        } catch {
          // ignore malformed ws message
        }
      };

      ws.onclose = () => {
        this.wsConnected = false;
        this.ws = null;
        if (this.user) {
          if (this.wsReconnectTimer !== null) {
            window.clearTimeout(this.wsReconnectTimer);
          }
          this.wsReconnectTimer = window.setTimeout(() => {
            this.connectWS();
          }, 2500);
        }
      };
    },

    disconnectWS() {
      if (this.wsReconnectTimer !== null) {
        window.clearTimeout(this.wsReconnectTimer);
        this.wsReconnectTimer = null;
      }
      if (this.ws) {
        this.ws.close();
        this.ws = null;
      }
      this.wsConnected = false;
    },

    watchJobLog(jobId: string, cb: (chunk: string) => void): () => void {
      if (!this.logSubscribers[jobId]) {
        this.logSubscribers[jobId] = new Set();
      }
      this.logSubscribers[jobId].add(cb);
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'watch_job', job_id: jobId }));
      }
      return () => {
        const set = this.logSubscribers[jobId];
        if (set) {
          set.delete(cb);
          if (set.size === 0) {
            delete this.logSubscribers[jobId];
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
              this.ws.send(JSON.stringify({ type: 'unwatch_job', job_id: jobId }));
            }
          }
        }
      };
    },
  },
});
