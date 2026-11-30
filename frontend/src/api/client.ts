import axios, { AxiosError } from 'axios';
import type {
  Activity,
  APIKey,
  AppConfig,
  BootstrapPayload,
  Category,
  EventItem,
  Job,
  JobSummary,
  Plugin,
  SchedulerState,
  SystemMetrics,
  Timing,
  User,
} from '../types/api';

const http = axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
  timeout: 30000,
});

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('cronicle_session_id');
  if (token) {
    config.headers.Authorization = 'Bearer ' + token;
  }
  return config;
});

http.interceptors.response.use(
  (resp) => resp,
  (err: AxiosError<{ message?: string; description?: string }>) => {
    const respData = err.response && err.response.data;
    const msg =
      (respData && (respData.message || respData.description)) ||
      err.message ||
      'Request failed';
    return Promise.reject(new Error(msg));
  }
);

export const api = {
  async getAppConfig() {
    const { data } = await http.get<{
      code: number;
      version: string;
      hostname: string;
      config: AppConfig;
    }>('/app/config');
    return data;
  },

  async login(username: string, password: string) {
    const { data } = await http.post<{
      code: number;
      session_id: string;
      user: User;
      bootstrap: BootstrapPayload;
    }>('/auth/login', { username, password });
    return data;
  },

  async register(payload: {
    username: string;
    password: string;
    full_name: string;
    email: string;
  }) {
    const { data } = await http.post<{ code: number; user: User }>('/auth/register', payload);
    return data;
  },

  async logout() {
    await http.post('/auth/logout');
  },

  async me() {
    const { data } = await http.get<{
      code: number;
      session_id: string;
      user: User;
      bootstrap: BootstrapPayload;
    }>('/auth/me');
    return data;
  },

  async updateAccount(payload: {
    username?: string;
    old_password: string;
    new_password?: string;
    full_name?: string;
    email?: string;
  }) {
    const { data } = await http.put<{ code: number; user: User }>('/account', payload);
    return data;
  },

  async deleteAccount(password: string) {
    await http.delete('/account', { data: { password } });
  },

  // Users
  async listUsers() {
    const { data } = await http.get<{ code: number; rows: User[]; total: number }>('/users');
    return data;
  },
  async createUser(payload: Partial<User> & { password: string }) {
    const { data } = await http.post<{ code: number; user: User }>('/users', payload);
    return data;
  },
  async updateUser(username: string, payload: Partial<User> & { password?: string }) {
    const { data } = await http.put<{ code: number; user: User }>(
      '/users/' + encodeURIComponent(username),
      payload
    );
    return data;
  },
  async deleteUser(username: string) {
    await http.delete('/users/' + encodeURIComponent(username));
  },

  // API Keys
  async listAPIKeys() {
    const { data } = await http.get<{ code: number; rows: APIKey[] }>('/api-keys');
    return data;
  },
  async createAPIKey(payload: Partial<APIKey>) {
    const { data } = await http.post<{ code: number; id: string; api_key: APIKey }>(
      '/api-keys',
      payload
    );
    return data;
  },
  async updateAPIKey(id: string, payload: Partial<APIKey>) {
    const { data } = await http.put<{ code: number; api_key: APIKey }>(
      '/api-keys/' + encodeURIComponent(id),
      payload
    );
    return data;
  },
  async deleteAPIKey(id: string) {
    await http.delete('/api-keys/' + encodeURIComponent(id));
  },

  // Categories
  async listCategories() {
    const { data } = await http.get<{ code: number; rows: Category[] }>('/categories');
    return data;
  },
  async createCategory(payload: Partial<Category>) {
    const { data } = await http.post<{ code: number; id: string; category: Category }>(
      '/categories',
      payload
    );
    return data;
  },
  async updateCategory(id: string, payload: Partial<Category> & { abort_jobs?: boolean }) {
    const { data } = await http.put<{ code: number; category: Category }>(
      '/categories/' + encodeURIComponent(id),
      payload
    );
    return data;
  },
  async deleteCategory(id: string) {
    await http.delete('/categories/' + encodeURIComponent(id));
  },

  // Plugins
  async listPlugins() {
    const { data } = await http.get<{ code: number; rows: Plugin[] }>('/plugins');
    return data;
  },
  async createPlugin(payload: Partial<Plugin>) {
    const { data } = await http.post<{ code: number; id: string; plugin: Plugin }>(
      '/plugins',
      payload
    );
    return data;
  },
  async updatePlugin(id: string, payload: Partial<Plugin> & { abort_jobs?: boolean }) {
    const { data } = await http.put<{ code: number; plugin: Plugin }>(
      '/plugins/' + encodeURIComponent(id),
      payload
    );
    return data;
  },
  async deletePlugin(id: string) {
    await http.delete('/plugins/' + encodeURIComponent(id));
  },

  // Events
  async listEvents() {
    const { data } = await http.get<{ code: number; rows: EventItem[] }>('/events');
    return data;
  },
  async getEvent(id: string) {
    const { data } = await http.get<{
      code: number;
      event: EventItem;
      jobs: Job[];
      queue: number;
    }>('/events/' + encodeURIComponent(id));
    return data;
  },
  async createEvent(payload: Partial<EventItem>) {
    const { data } = await http.post<{ code: number; id: string; event: EventItem }>(
      '/events',
      payload
    );
    return data;
  },
  async updateEvent(
    id: string,
    payload: Partial<EventItem> & { reset_cursor?: number; abort_jobs?: boolean }
  ) {
    const { data } = await http.put<{ code: number; event: EventItem }>(
      '/events/' + encodeURIComponent(id),
      payload
    );
    return data;
  },
  async deleteEvent(id: string) {
    await http.delete('/events/' + encodeURIComponent(id));
  },
  async runEvent(
    id: string,
    payload?: Partial<EventItem> & { now?: number; params?: Record<string, unknown> }
  ) {
    const { data } = await http.post<{ code: number; ids: string[]; queue: number }>(
      '/events/' + encodeURIComponent(id) + '/run',
      payload || {}
    );
    return data;
  },
  async flushEventQueue(id: string) {
    await http.post('/events/' + encodeURIComponent(id) + '/flush-queue');
  },
  async getEventHistory(id: string, offset = 0, limit = 50) {
    const { data } = await http.get<{ code: number; rows: JobSummary[]; total: number }>(
      '/events/' + encodeURIComponent(id) + '/history',
      { params: { offset, limit } }
    );
    return data;
  },
  async parseCrontab(expression: string) {
    const { data } = await http.post<{ code: number; timing: Timing }>('/crontab/parse', {
      expression,
    });
    return data;
  },

  // Jobs
  async getJob(id: string) {
    const { data } = await http.get<{ code: number; job: Job; token: string }>(
      '/jobs/' + encodeURIComponent(id)
    );
    return data;
  },
  async listJobHistory(params: { event_id?: string; offset?: number; limit?: number }) {
    const { data } = await http.get<{ code: number; rows: JobSummary[]; total: number }>(
      '/jobs/history',
      { params }
    );
    return data;
  },
  async abortJob(id: string) {
    await http.post('/jobs/' + encodeURIComponent(id) + '/abort');
  },
  async deleteJob(id: string) {
    await http.delete('/jobs/' + encodeURIComponent(id));
  },
  async getJobLogText(id: string, token?: string) {
    const { data } = await http.get<string>('/jobs/' + encodeURIComponent(id) + '/log', {
      params: token ? { t: token } : {},
      responseType: 'text',
    });
    return data;
  },
  getJobLogDownloadURL(id: string, token?: string) {
    const base = '/api/v1/jobs/' + encodeURIComponent(id) + '/log?download=1';
    return token ? base + '&t=' + encodeURIComponent(token) : base;
  },

  // System
  async updateSchedulerState(enabled: boolean) {
    const { data } = await http.put<{ code: number; state: SchedulerState }>('/system/state', {
      enabled,
    });
    return data;
  },
  async listActivity(offset = 0, limit = 50) {
    const { data } = await http.get<{ code: number; rows: Activity[]; total: number }>(
      '/system/activity',
      { params: { offset, limit } }
    );
    return data;
  },
  async getSystemStatus() {
    const { data } = await http.get<{ code: number; metrics: SystemMetrics }>('/system/status');
    return data;
  },
};
