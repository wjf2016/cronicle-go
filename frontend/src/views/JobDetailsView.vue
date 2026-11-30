<template>
  <div v-loading="loading">
    <el-alert
      v-if="loadError"
      type="error"
      :title="loadError"
      show-icon
      :closable="false"
      class="cr-mb-16"
    />

    <template v-if="displayJob">
      <!-- 顶部标题与操作栏 -->
      <section class="cr-card">
        <div class="cr-section-header">
          <div>
            <h2 class="cr-section-title">
              {{ t('jobDetails.title') }}: {{ displayJob.id }}
              <el-tag
                v-if="!displayJob.complete"
                type="warning"
                size="small"
              >
                {{ t('jobDetails.watchingLive') }}
              </el-tag>
              <el-tag
                v-else
                :type="displayJob.code === 0 ? 'success' : 'danger'"
                size="small"
              >
                {{ displayJob.code === 0 ? t('common.success') : t('common.failed') + ' (' + displayJob.code + ')' }}
              </el-tag>
            </h2>
            <p v-if="displayDescription" class="cr-muted">{{ displayDescription }}</p>
          </div>

          <div class="cr-gap-8">
            <el-button
              v-if="displayJob.complete && store.hasPrivilege('run_events')"
              type="primary"
              @click="handleRunAgain"
            >
              {{ t('jobDetails.runAgain') }}
            </el-button>
            <el-button
              v-if="!displayJob.complete && store.hasPrivilege('abort_events')"
              type="danger"
              @click="handleAbort"
            >
              {{ t('jobDetails.abortJob') }}
            </el-button>
            <el-button v-if="logToken" @click="downloadLog">
              {{ t('jobDetails.downloadLog') }}
            </el-button>
            <el-button
              v-if="displayJob.complete && store.isAdmin"
              type="danger"
              plain
              @click="handleDelete"
            >
              {{ t('jobDetails.deleteJob') }}
            </el-button>
          </div>
        </div>

        <el-progress
          v-if="!displayJob.complete"
          :percentage="Math.round((displayJob.progress || 0) * 100)"
          :stroke-width="16"
          class="cr-mb-16"
        />

        <el-descriptions :column="3" border>
          <el-descriptions-item :label="t('home.eventName')">
            <router-link :to="'/schedule/' + displayJob.event + '/edit'">{{ displayJob.event_title }}</router-link>
          </el-descriptions-item>
          <el-descriptions-item :label="t('common.category')">
            {{ formatCategoryTitle(displayJob.category, displayJob.category_title, t) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('common.plugin')">
            {{ formatPluginTitle(displayJob.plugin, displayJob.plugin_title, t) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('jobDetails.source')">{{ displayJob.source || '--' }}</el-descriptions-item>
          <el-descriptions-item :label="t('common.hostname')">{{ displayJob.hostname }}</el-descriptions-item>
          <el-descriptions-item :label="t('home.pid')">{{ displayJob.pid || '--' }}</el-descriptions-item>
          <el-descriptions-item :label="t('history.startTime')">
            {{ formatDateTime(displayJob.time_start, store.locale) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('history.elapsedTime')">
            {{ formatDuration(displayJob.elapsed, true) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('history.logSize')">
            {{ formatBytes(displayJob.log_file_size) }}
          </el-descriptions-item>
        </el-descriptions>
      </section>

      <!-- 资源指标与性能图表 -->
      <el-row :gutter="16" class="cr-mb-16">
        <el-col :xs="24" :md="12">
          <el-card shadow="never">
            <template #header>{{ t('jobDetails.metrics') }}</template>
            <el-descriptions :column="1" border>
              <el-descriptions-item :label="t('jobDetails.cpuUsage')">
                {{ formatCpuSummary(displayJob) }}
              </el-descriptions-item>
              <el-descriptions-item :label="t('jobDetails.memUsage')">
                {{ formatMemSummary(displayJob) }}
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-col>
        <el-col :xs="24" :md="12">
          <el-card shadow="never">
            <template #header>{{ t('jobDetails.perfMetrics') }}</template>
            <div v-if="hasPerfPieData" ref="perfChartRef" class="cr-chart-box-sm"></div>
            <div v-else-if="perfTotalSeconds !== null" class="cr-muted">
              {{ t('jobDetails.totalPerfElapsed') }}: {{ formatDuration(perfTotalSeconds, true) }}
            </div>
            <div v-else class="cr-muted">{{ t('common.none') }}</div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 结构化表格报告 -->
      <section v-if="displayJob.table" class="cr-card">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ displayJob.table.title || t('jobDetails.statsTable') }}</h3>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="tableRows" stripe>
            <el-table-column
              v-for="(col, idx) in displayJob.table.header"
              :key="idx"
              :prop="'c' + idx"
              :label="col"
            />
          </el-table>
        </div>
        <p v-if="displayJob.table.caption" class="cr-muted cr-mt-12">{{ displayJob.table.caption }}</p>
      </section>

      <!-- 安全净化后的 HTML 报告 -->
      <section v-if="displayJob.html" class="cr-card">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ displayJob.html.title || t('jobDetails.htmlReport') }}</h3>
        </div>
        <div ref="htmlReportRef" class="cr-html-report"></div>
        <p v-if="displayJob.html.caption" class="cr-muted cr-mt-12">{{ displayJob.html.caption }}</p>
      </section>

      <!-- 实时/全量作业日志 -->
      <section class="cr-card">
        <div class="cr-section-header">
          <h3 class="cr-section-title">
            {{ displayJob.complete ? t('jobDetails.jobLog') : t('jobDetails.liveLog') }}
          </h3>
          <div class="cr-gap-8">
            <span class="cr-copy-wrap">
              <span
                class="cr-copy-status"
                :class="{ 'is-visible': Boolean(logCopyStatus) }"
                role="status"
              >
                {{ logCopyStatus === 'ok' ? t('common.copied') : logCopyStatus === 'fail' ? t('common.copyFailed') : '' }}
              </span>
              <el-button size="small" @click="copyLog">{{ t('common.copy') }}</el-button>
            </span>
            <el-button size="small" @click="reloadLog">{{ t('common.refresh') }}</el-button>
          </div>
        </div>
        <pre ref="logPreRef" class="cr-log-viewer cr-scroll">{{ cleanLogContent || t('common.loading') }}</pre>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import * as echarts from 'echarts';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import {
  copyTextToClipboard,
  formatBytes,
  formatCategoryTitle,
  formatDateTime,
  formatDuration,
  formatPluginTitle,
  safeInjectUntrustedHTML,
  stripAnsi,
} from '../utils/format';
import type { Job } from '../types/api';

const route = useRoute();
const router = useRouter();
const store = useAppStore();
const { t } = useI18n();

const jobId = computed(() => String(route.params.id || ''));
const fetchedJob = ref<Job | null>(null);
const logToken = ref('');
const logContent = ref('');
const logCopyStatus = ref<'ok' | 'fail' | ''>('');
const loading = ref(false);
const loadError = ref('');

const htmlReportRef = ref<HTMLElement | null>(null);
const logPreRef = ref<HTMLElement | null>(null);
const perfChartRef = ref<HTMLElement | null>(null);
let perfChart: echarts.ECharts | null = null;
let stopWatchLog: (() => void) | null = null;
let copyStatusTimer: number | null = null;

const displayJob = computed<Job | null>(() => {
  const active = store.activeJobs[jobId.value];
  if (active) return active;
  return fetchedJob.value;
});

const displayDescription = computed(() =>
  displayJob.value && displayJob.value.description ? stripAnsi(displayJob.value.description) : ''
);

const cleanLogContent = computed(() => stripAnsi(logContent.value));

const hasPerfPieData = computed(() => {
  const j = displayJob.value;
  return Boolean(
    j &&
      j.perf &&
      typeof j.perf === 'object' &&
      Object.keys(j.perf).some((k) => k !== 'total')
  );
});

const perfTotalSeconds = computed<number | null>(() => {
  const j = displayJob.value;
  if (!j || !j.perf || typeof j.perf !== 'object') return null;
  if (j.perf.total === undefined || j.perf.total === null) return null;
  const num = Number(j.perf.total);
  return Number.isFinite(num) ? num : null;
});

const tableRows = computed(() => {
  const j = displayJob.value;
  if (!j || !j.table || !j.table.rows) return [];
  return j.table.rows.map((row) => {
    const obj: Record<string, unknown> = {};
    for (let i = 0; i < row.length; i++) {
      obj['c' + i] = row[i];
    }
    return obj;
  });
});

function formatCpuSummary(j: Job): string {
  const cur = j.cpu ? j.cpu.current : 0;
  const min = j.cpu ? j.cpu.min : 0;
  const max = j.cpu ? j.cpu.max : 0;
  const avg = j.cpu && j.cpu.count ? j.cpu.total / j.cpu.count : 0;
  return `${cur.toFixed(1)}% / ${min.toFixed(1)}% / ${avg.toFixed(1)}% / ${max.toFixed(1)}%`;
}

function formatMemSummary(j: Job): string {
  const cur = j.mem ? j.mem.current : 0;
  const min = j.mem ? j.mem.min : 0;
  const max = j.mem ? j.mem.max : 0;
  const avg = j.mem && j.mem.count ? j.mem.total / j.mem.count : 0;
  return `${formatBytes(cur)} / ${formatBytes(min)} / ${formatBytes(avg)} / ${formatBytes(max)}`;
}

async function loadJob() {
  if (!jobId.value) return;
  loading.value = true;
  loadError.value = '';
  if (stopWatchLog) {
    stopWatchLog();
    stopWatchLog = null;
  }

  try {
    const resp = await api.getJob(jobId.value);
    fetchedJob.value = resp.job;
    logToken.value = resp.token;
    await reloadLog();

    if (!resp.job.complete) {
      stopWatchLog = store.watchJobLog(jobId.value, (chunk) => {
        logContent.value += chunk;
        nextTick(() => {
          if (logPreRef.value) {
            logPreRef.value.scrollTop = logPreRef.value.scrollHeight;
          }
        });
      });
    }

    await nextTick();
    renderExtras();
  } catch (err) {
    if (err instanceof Error) loadError.value = err.message;
  } finally {
    loading.value = false;
  }
}

async function reloadLog() {
  try {
    const text = await api.getJobLogText(jobId.value, logToken.value);
    logContent.value = text;
    await nextTick();
    if (logPreRef.value) {
      logPreRef.value.scrollTop = logPreRef.value.scrollHeight;
    }
  } catch {
    logContent.value = '';
  }
}

function renderExtras() {
  const j = displayJob.value;
  if (!j) return;

  if (j.html && j.html.content && htmlReportRef.value) {
    safeInjectUntrustedHTML(htmlReportRef.value, j.html.content);
  }

  if (hasPerfPieData.value && perfChartRef.value && j.perf && typeof j.perf === 'object') {
    if (!perfChart) perfChart = echarts.init(perfChartRef.value);
    const data = Object.entries(j.perf)
      .filter(([k]) => k !== 'total')
      .map(([name, value]) => ({ name, value: Number(value) }));
    perfChart.setOption({
      tooltip: { trigger: 'item' },
      series: [{ type: 'pie', radius: ['40%', '70%'], data }],
    });
  }
}

function downloadLog() {
  window.open(api.getJobLogDownloadURL(jobId.value, logToken.value), '_blank');
}

async function copyLog() {
  let text = cleanLogContent.value;
  if (!text) {
    try {
      text = stripAnsi(await api.getJobLogText(jobId.value, logToken.value));
      logContent.value = text;
    } catch {
      text = '';
    }
  }
  const ok = await copyTextToClipboard(text);
  if (copyStatusTimer !== null) {
    window.clearTimeout(copyStatusTimer);
  }
  logCopyStatus.value = ok ? 'ok' : 'fail';
  copyStatusTimer = window.setTimeout(() => {
    logCopyStatus.value = '';
    copyStatusTimer = null;
  }, 1800);
  if (ok) {
    ElMessage.success(t('common.copied'));
  } else {
    ElMessage.error(t('common.copyFailed'));
  }
}

async function handleRunAgain() {
  if (!displayJob.value) return;
  try {
    const res = await api.runEvent(displayJob.value.event);
    if (res.ids && res.ids.length > 0) {
      await router.push('/jobs/' + res.ids[0]);
    } else {
      ElMessage.success(t('home.eventQueues') + ': ' + res.queue);
    }
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  }
}

async function handleAbort() {
  try {
    await ElMessageBox.confirm(t('home.abortConfirm', { id: jobId.value }), t('common.confirm'), {
      type: 'warning',
    });
    await api.abortJob(jobId.value);
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

async function handleDelete() {
  try {
    await ElMessageBox.confirm(
      t('jobDetails.deleteConfirm', { id: jobId.value }),
      t('common.confirm'),
      { type: 'warning' }
    );
    await api.deleteJob(jobId.value);
    ElMessage.success(t('common.success'));
    await router.push('/history');
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// 当活动作业结束或收到完成事件通知时，自动刷新完整数据库归档结果
watch(
  () => ({
    active: Boolean(store.activeJobs[jobId.value]),
    completedSeq:
      store.lastCompletedJob && store.lastCompletedJob.id === jobId.value
        ? store.lastCompletedJob.seq
        : 0,
  }),
  (next, prev) => {
    const endedFromActive = prev.active && !next.active;
    const completedNoticeArrived =
      next.completedSeq > prev.completedSeq && (!fetchedJob.value || !fetchedJob.value.complete);
    if (endedFromActive || completedNoticeArrived) {
      loadJob();
    }
  }
);

watch(jobId, () => {
  if (perfChart) {
    perfChart.dispose();
    perfChart = null;
  }
  loadJob();
});

onMounted(loadJob);
onUnmounted(() => {
  if (stopWatchLog) stopWatchLog();
  if (copyStatusTimer !== null) window.clearTimeout(copyStatusTimer);
  if (perfChart) {
    perfChart.dispose();
    perfChart = null;
  }
});
</script>
