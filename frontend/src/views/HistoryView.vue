<template>
  <div>
    <section class="cr-card">
      <div class="cr-section-header">
        <h2 class="cr-section-title">{{ t('history.title') }}</h2>
        <div class="cr-toolbar">
          <el-select
            v-model="selectedEventId"
            clearable
            filterable
            :placeholder="t('history.filterByEvent')"
            class="cr-w-220"
            @change="onEventFilterChange"
          >
            <el-option v-for="ev in store.schedule" :key="ev.id" :label="ev.title" :value="ev.id" />
          </el-select>
          <el-button @click="loadData">{{ t('common.refresh') }}</el-button>
        </div>
      </div>

      <!-- 选定事件时展示统计摘要与 ECharts 趋势图表 -->
      <template v-if="selectedEventId && rows.length > 0">
        <div class="cr-stats-grid">
          <div class="cr-stat-box">
            <div class="cr-stat-label">{{ t('history.successRate') }}</div>
            <div class="cr-stat-value">{{ eventStats.successRate }}</div>
          </div>
          <div class="cr-stat-box">
            <div class="cr-stat-label">{{ t('history.avgElapsed') }}</div>
            <div class="cr-stat-value">{{ formatDuration(eventStats.avgElapsed, true) }}</div>
          </div>
          <div class="cr-stat-box">
            <div class="cr-stat-label">{{ t('history.avgCpu') }}</div>
            <div class="cr-stat-value">{{ eventStats.avgCpu.toFixed(1) }}%</div>
          </div>
          <div class="cr-stat-box">
            <div class="cr-stat-label">{{ t('history.avgMem') }}</div>
            <div class="cr-stat-value">{{ formatBytes(eventStats.avgMem) }}</div>
          </div>
        </div>

        <el-row :gutter="16" class="cr-mb-16">
          <el-col :xs="24" :md="12">
            <el-card shadow="never">
              <template #header>{{ t('history.cpuHistory') }}</template>
              <div ref="cpuChartRef" class="cr-chart-box-sm"></div>
            </el-card>
          </el-col>
          <el-col :xs="24" :md="12">
            <el-card shadow="never">
              <template #header>{{ t('history.memHistory') }}</template>
              <div ref="memChartRef" class="cr-chart-box-sm"></div>
            </el-card>
          </el-col>
        </el-row>
      </template>

      <div class="cr-table-wrapper" tabindex="0" role="region" :aria-label="t('history.title')">
        <el-table v-loading="loading" :data="rows" row-key="id" stripe>
          <el-table-column :label="t('home.jobId')" width="150">
            <template #default="{ row }">
              <router-link :to="'/jobs/' + row.id">{{ row.id }}</router-link>
            </template>
          </el-table-column>
          <el-table-column :label="t('home.eventName')" min-width="180">
            <template #default="{ row }">
              <el-link type="primary" @click="selectEvent(row.event)">{{ row.event_title }}</el-link>
            </template>
          </el-table-column>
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
          <el-table-column :label="t('history.result')" width="110">
            <template #default="{ row }">
              <el-tag :type="row.code === 0 ? 'success' : 'danger'" size="small">
                {{ row.code === 0 ? t('common.success') : t('common.failed') + ' (' + row.code + ')' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('history.startTime')" width="180">
            <template #default="{ row }">{{ formatDateTime(row.time_start, store.locale) }}</template>
          </el-table-column>
          <el-table-column :label="t('history.elapsedTime')" width="110">
            <template #default="{ row }">{{ formatDuration(row.elapsed, true) }}</template>
          </el-table-column>
          <el-table-column :label="t('history.logSize')" width="110">
            <template #default="{ row }">{{ formatBytes(row.log_file_size) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="cr-pagination-wrap">
        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="loadData"
        />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import * as echarts from 'echarts';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import { formatBytes, formatCategoryTitle, formatDateTime, formatDuration, formatPluginTitle } from '../utils/format';
import type { JobSummary } from '../types/api';

const route = useRoute();
const router = useRouter();
const store = useAppStore();
const { t } = useI18n();

const selectedEventId = ref<string>(typeof route.query.event === 'string' ? route.query.event : '');
const rows = ref<JobSummary[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = 25;
const loading = ref(false);

const cpuChartRef = ref<HTMLElement | null>(null);
const memChartRef = ref<HTMLElement | null>(null);
let cpuChart: echarts.ECharts | null = null;
let memChart: echarts.ECharts | null = null;

const eventStats = computed(() => {
  const list = rows.value;
  if (!list.length) {
    return { successRate: '0%', avgElapsed: 0, avgCpu: 0, avgMem: 0 };
  }
  let okCount = 0;
  let elapsedSum = 0;
  let cpuSum = 0;
  let memSum = 0;
  for (const j of list) {
    if (j.code === 0) okCount++;
    elapsedSum += j.elapsed || 0;
    const cpuAvg = j.cpu && j.cpu.count ? j.cpu.total / j.cpu.count : 0;
    const memAvg = j.mem && j.mem.count ? j.mem.total / j.mem.count : 0;
    cpuSum += cpuAvg;
    memSum += memAvg;
  }
  return {
    successRate: ((okCount / list.length) * 100).toFixed(1) + '%',
    avgElapsed: elapsedSum / list.length,
    avgCpu: cpuSum / list.length,
    avgMem: memSum / list.length,
  };
});

async function loadData() {
  loading.value = true;
  try {
    const offset = (page.value - 1) * pageSize;
    const resp = await api.listJobHistory({
      event_id: selectedEventId.value || undefined,
      offset,
      limit: pageSize,
    });
    rows.value = resp.rows;
    total.value = resp.total;
    await nextTick();
    renderCharts();
  } finally {
    loading.value = false;
  }
}

function renderCharts() {
  if (!selectedEventId.value || rows.value.length === 0) {
    disposeCharts();
    return;
  }
  const ordered = [...rows.value].reverse();
  const labels = ordered.map((j) => formatDateTime(j.time_start, store.locale));
  const cpuSeries = ordered.map((j) => Number((j.cpu && j.cpu.max ? j.cpu.max : 0).toFixed(2)));
  const memSeries = ordered.map((j) =>
    Number((((j.mem && j.mem.max ? j.mem.max : 0) / (1024 * 1024))).toFixed(2))
  );

  if (cpuChartRef.value) {
    if (!cpuChart) cpuChart = echarts.init(cpuChartRef.value);
    cpuChart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 45, right: 16, top: 20, bottom: 28 },
      xAxis: { type: 'category', data: labels },
      yAxis: { type: 'value', name: '%' },
      series: [{ type: 'line', smooth: true, data: cpuSeries, name: 'Peak CPU %' }],
    });
  }
  if (memChartRef.value) {
    if (!memChart) memChart = echarts.init(memChartRef.value);
    memChart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 50, right: 16, top: 20, bottom: 28 },
      xAxis: { type: 'category', data: labels },
      yAxis: { type: 'value', name: 'MB' },
      series: [{ type: 'line', smooth: true, data: memSeries, name: 'Peak Memory MB' }],
    });
  }
}

function disposeCharts() {
  if (cpuChart) {
    cpuChart.dispose();
    cpuChart = null;
  }
  if (memChart) {
    memChart.dispose();
    memChart = null;
  }
}

function selectEvent(id: string) {
  selectedEventId.value = id;
  onEventFilterChange();
}

function onEventFilterChange() {
  page.value = 1;
  router.replace({ query: selectedEventId.value ? { event: selectedEventId.value } : {} });
  loadData();
}

onMounted(loadData);
onUnmounted(disposeCharts);
watch(
  () => route.query.event,
  (val) => {
    const nextId = typeof val === 'string' ? val : '';
    if (nextId !== selectedEventId.value) {
      selectedEventId.value = nextId;
      page.value = 1;
      loadData();
    }
  }
);
</script>
