<template>
  <div>
    <!-- 运行概览卡片 -->
    <div class="cr-stats-wrap">
      <div class="cr-stats-grid cr-stats-grid--overview">
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.totalEvents') }}</div>
          <div class="cr-stat-value">{{ enabledEventCount }} / {{ store.schedule.length }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.jobsCompletedToday') }}</div>
          <div class="cr-stat-value">{{ stats.jobs_completed }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.jobsFailedToday') }}</div>
          <div class="cr-stat-value">{{ stats.jobs_failed }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.successRate') }}</div>
          <div class="cr-stat-value">{{ successRateText }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.cpuUsage') }}</div>
          <div class="cr-stat-value">{{ totalCpu.toFixed(1) }}%</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.memUsage') }}</div>
          <div class="cr-stat-value">{{ formatBytes(totalMem) }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.uptime') }}</div>
          <div class="cr-stat-value">{{ formatDuration(store.systemMetrics.uptime) }}</div>
        </div>
        <div class="cr-stat-box">
          <div class="cr-stat-label">{{ t('home.totalCategories') }} / {{ t('home.totalPlugins') }}</div>
          <div class="cr-stat-value">{{ store.categories.length }} / {{ store.plugins.length }}</div>
        </div>
      </div>
    </div>

    <!-- 活动作业 -->
    <section class="cr-card">
      <div class="cr-section-header">
        <h3 class="cr-section-title">{{ t('home.activeJobs') }} ({{ activeJobList.length }})</h3>
      </div>
      <div v-if="activeJobList.length === 0" class="cr-muted">
        {{ t('home.noActiveJobs') }}
      </div>
      <div v-else class="cr-table-wrapper" tabindex="0" role="region" :aria-label="t('home.activeJobs')">
        <el-table :data="activeJobList" row-key="id" stripe>
          <el-table-column prop="id" :label="t('home.jobId')" width="150">
            <template #default="{ row }">
              <router-link :to="'/jobs/' + row.id">{{ row.id }}</router-link>
            </template>
          </el-table-column>
          <el-table-column prop="event_title" :label="t('home.eventName')" min-width="180" />
          <el-table-column :label="t('common.category')" width="130">
            <template #default="{ row }">
              {{ formatCategoryTitle(row.category, row.category_title, t) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('common.plugin')" width="130">
            <template #default="{ row }">
              {{ formatPluginTitle(row.plugin, row.plugin_title, t) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('home.progress')" width="170">
            <template #default="{ row }">
              <el-progress :percentage="Math.round((row.progress || 0) * 100)" :stroke-width="14" />
            </template>
          </el-table-column>
          <el-table-column :label="t('home.elapsed')" width="100">
            <template #default="{ row }">
              {{ formatDuration(row.elapsed, true) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('home.pid')" width="90">
            <template #default="{ row }">
              {{ row.pid || '--' }}
            </template>
          </el-table-column>
          <el-table-column :label="t('common.actions')" width="110" fixed="right">
            <template #default="{ row }">
              <el-button
                v-if="store.hasPrivilege('abort_events')"
                size="small"
                type="danger"
                plain
                @click="handleAbort(row.id)"
              >
                {{ t('home.abort') }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </section>

    <!-- 排队队列 -->
    <section v-if="queuedList.length > 0" class="cr-card">
      <div class="cr-section-header">
        <h3 class="cr-section-title">{{ t('home.eventQueues') }}</h3>
      </div>
      <div class="cr-table-wrapper" tabindex="0">
        <el-table :data="queuedList" stripe>
          <el-table-column prop="title" :label="t('home.eventName')" min-width="200" />
          <el-table-column prop="count" :label="t('home.eventQueues')" width="120" />
          <el-table-column :label="t('common.actions')" width="140">
            <template #default="{ row }">
              <el-button
                v-if="store.hasPrivilege('abort_events')"
                size="small"
                type="warning"
                plain
                @click="handleFlushQueue(row.id, row.title)"
              >
                {{ t('home.flushQueue') }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </section>

    <!-- 即将执行事件 -->
    <section class="cr-card">
      <div class="cr-section-header">
        <h3 class="cr-section-title">{{ t('home.upcomingEvents') }}</h3>
        <div class="cr-toolbar">
          <el-input
            v-model="filterKeyword"
            :placeholder="t('home.filterKeyword')"
            clearable
            class="cr-w-180"
          />
          <el-select v-model="filterCategory" class="cr-w-140" clearable :placeholder="t('home.allCategories')">
            <el-option
              v-for="cat in store.categories"
              :key="cat.id"
              :label="formatCategoryTitle(cat.id, cat.title, t)"
              :value="cat.id"
            />
          </el-select>
          <el-select v-model="filterPlugin" class="cr-w-140" clearable :placeholder="t('home.allPlugins')">
            <el-option
              v-for="plug in store.plugins"
              :key="plug.id"
              :label="formatPluginTitle(plug.id, plug.title, t)"
              :value="plug.id"
            />
          </el-select>
        </div>
      </div>

      <div class="cr-table-wrapper" tabindex="0" role="region" :aria-label="t('home.upcomingEvents')">
        <el-table :data="upcomingEvents" row-key="id" stripe>
          <el-table-column :label="t('home.eventName')" min-width="200">
            <template #default="{ row }">
              <router-link :to="'/schedule/' + row.id + '/edit'">{{ row.title }}</router-link>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.category')" width="140">
            <template #default="{ row }">
              {{ categoryName(row.category) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('common.plugin')" width="140">
            <template #default="{ row }">
              {{ pluginName(row.plugin) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('home.timing')" min-width="180">
            <template #default="{ row }">
              {{ summarizeTiming(row.timing, store.locale) }}
            </template>
          </el-table-column>
          <el-table-column :label="t('home.nextRun')" width="180">
            <template #default="{ row }">
              {{ row.nextEpoch ? formatDateTime(row.nextEpoch, store.locale) : '--' }}
            </template>
          </el-table-column>
          <el-table-column :label="t('home.countdown')" width="120">
            <template #default="{ row }">
              {{ row.nextEpoch ? formatDuration(Math.max(0, row.nextEpoch - nowSec)) : '--' }}
            </template>
          </el-table-column>
          <el-table-column :label="t('common.actions')" width="110" fixed="right">
            <template #default="{ row }">
              <el-button
                v-if="store.hasPrivilege('run_events')"
                size="small"
                type="primary"
                plain
                @click="handleRunNow(row.id, row.title)"
              >
                {{ t('home.runNow') }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import {
  computeNextRunEpoch,
  formatBytes,
  formatCategoryTitle,
  formatDateTime,
  formatDuration,
  formatPluginTitle,
  summarizeTiming,
} from '../utils/format';

const store = useAppStore();
const { t } = useI18n();

const filterKeyword = ref('');
const filterCategory = ref('');
const filterPlugin = ref('');
const nowSec = ref(Math.floor(Date.now() / 1000));
let clockTimer: number | null = null;

onMounted(() => {
  clockTimer = window.setInterval(() => {
    nowSec.value = Math.floor(Date.now() / 1000);
  }, 1000);
});

onUnmounted(() => {
  if (clockTimer !== null) {
    window.clearInterval(clockTimer);
  }
});

const stats = computed(() => store.state.stats);
const enabledEventCount = computed(() => store.schedule.filter((e) => e.enabled).length);
const successRateText = computed(() => {
  const total = stats.value.jobs_completed || 0;
  if (total === 0) return '100%';
  const ok = Math.max(0, total - (stats.value.jobs_failed || 0));
  return ((ok / total) * 100).toFixed(1) + '%';
});

const activeJobList = computed(() => Object.values(store.activeJobs));

const totalCpu = computed(() => {
  let sum = store.systemMetrics.cpu_percent || 0;
  for (const job of activeJobList.value) {
    if (job.cpu) sum += job.cpu.current || 0;
  }
  return sum;
});

const totalMem = computed(() => {
  let sum = store.systemMetrics.mem_bytes || 0;
  for (const job of activeJobList.value) {
    if (job.mem) sum += job.mem.current || 0;
  }
  return sum;
});

const queuedList = computed(() => {
  const out: Array<{ id: string; title: string; count: number }> = [];
  for (const [id, count] of Object.entries(store.eventQueue)) {
    if (count > 0) {
      const ev = store.schedule.find((e) => e.id === id);
      out.push({ id, title: ev ? ev.title : id, count });
    }
  }
  return out;
});

const upcomingEvents = computed(() => {
  const kw = filterKeyword.value.trim().toLowerCase();
  const currentMinuteEpoch = Math.floor(nowSec.value / 60) * 60;
  const rows = store.schedule
    .filter((ev) => {
      if (!ev.enabled) return false;
      if (kw && !ev.title.toLowerCase().includes(kw)) return false;
      if (filterCategory.value && ev.category !== filterCategory.value) return false;
      if (filterPlugin.value && ev.plugin !== filterPlugin.value) return false;
      return true;
    })
    .map((ev) => ({
      ...ev,
      nextEpoch: computeNextRunEpoch(ev.timing, ev.timezone, currentMinuteEpoch),
    }));

  rows.sort((a, b) => {
    if (a.nextEpoch && b.nextEpoch) return a.nextEpoch - b.nextEpoch;
    if (a.nextEpoch) return -1;
    if (b.nextEpoch) return 1;
    return a.title.localeCompare(b.title);
  });
  return rows;
});

function categoryName(id: string): string {
  const c = store.categories.find((x) => x.id === id);
  return formatCategoryTitle(id, c ? c.title : id, t);
}

function pluginName(id: string): string {
  const p = store.plugins.find((x) => x.id === id);
  return formatPluginTitle(id, p ? p.title : id, t);
}

async function handleAbort(jobId: string) {
  try {
    await ElMessageBox.confirm(t('home.abortConfirm', { id: jobId }), t('common.confirm'), {
      type: 'warning',
    });
    await api.abortJob(jobId);
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

async function handleFlushQueue(eventId: string, title: string) {
  try {
    await ElMessageBox.confirm(t('home.flushQueueConfirm', { title }), t('common.confirm'), {
      type: 'warning',
    });
    await api.flushEventQueue(eventId);
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

async function handleRunNow(eventId: string, title: string) {
  try {
    await ElMessageBox.confirm(t('schedule.runConfirm', { title }), t('common.confirm'), {
      type: 'info',
    });
    const res = await api.runEvent(eventId);
    ElMessage.success(
      res.ids && res.ids.length > 0
        ? t('common.success') + ': ' + res.ids[0]
        : t('home.eventQueues') + ': ' + res.queue
    );
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}
</script>
