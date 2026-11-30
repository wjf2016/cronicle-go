<template>
  <div v-loading="loadingPage">
    <section class="cr-card cr-form-page">
      <div class="cr-section-header">
        <div class="cr-gap-8">
          <el-button @click="goBack">{{ t('common.back') }}</el-button>
          <h2 class="cr-section-title">
            {{ isEditing ? t('schedule.editEvent') : t('schedule.addEvent') }}
          </h2>
        </div>
        <div class="cr-gap-8">
          <el-button v-if="isEditing && store.hasPrivilege('create_events')" @click="copyAsNew">
            {{ t('schedule.copyEvent') }}
          </el-button>
          <el-button v-if="isEditing" @click="goHistory">
            {{ t('schedule.history') }}
          </el-button>
          <el-button @click="goBack">{{ t('common.cancel') }}</el-button>
          <el-button type="primary" :loading="saving" @click="saveEvent">
            {{ t('common.save') }}
          </el-button>
        </div>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" label-width="170px">
        <el-divider content-position="left">{{ t('schedule.basicInfo') }}</el-divider>

        <el-form-item :label="t('schedule.eventTitle')" prop="title">
          <el-input v-model="form.title" />
        </el-form-item>

        <el-form-item :label="t('schedule.eventEnabled')">
          <el-switch v-model="form.enabled" />
        </el-form-item>

        <el-form-item :label="t('common.category')" prop="category">
          <el-select v-model="form.category" class="cr-full-width">
            <el-option
              v-for="c in store.categories"
              :key="c.id"
              :label="formatCategoryTitle(c.id, c.title, t)"
              :value="c.id"
            />
          </el-select>
        </el-form-item>

        <el-form-item :label="t('common.plugin')" prop="plugin">
          <el-select v-model="form.plugin" class="cr-full-width" @change="onPluginChange">
            <el-option
              v-for="p in store.plugins"
              :key="p.id"
              :label="formatPluginTitle(p.id, p.title, t)"
              :value="p.id"
            />
          </el-select>
        </el-form-item>

        <!-- 时间设置（对齐旧版 Cronicle 布局与胶囊复选框交互） -->
        <el-divider content-position="left">{{ t('schedule.timingLabel') }}</el-divider>

        <el-form-item>
          <template #label>
            <span class="cr-timing-form-label">{{ t('schedule.timingLabel') }}:</span>
          </template>
          <div class="cr-timing-block">
            <div class="cr-timing-topbar">
              <div class="cr-timing-actions">
                <el-select v-model="timingPreset" class="cr-w-140" @change="applyTimingPreset">
                  <el-option :label="t('schedule.onDemand')" value="demand" />
                  <el-option :label="t('schedule.presetCustom')" value="custom" />
                  <el-option :label="t('schedule.presetYearly')" value="yearly" />
                  <el-option :label="t('schedule.presetMonthly')" value="monthly" />
                  <el-option :label="t('schedule.presetWeekly')" value="weekly" />
                  <el-option :label="t('schedule.presetDaily')" value="daily" />
                  <el-option :label="t('schedule.presetHourly')" value="hourly" />
                </el-select>
                <button type="button" class="cr-timing-btn" @click="applyToday2150">
                  <el-icon><Clock /></el-icon>
                  <span>{{ t('schedule.today2150') }}</span>
                </button>
                <button type="button" class="cr-timing-btn" @click="openCrontabImport">
                  <span>{{ t('schedule.importCrontab') }}</span>
                </button>
              </div>
              <div class="cr-timing-tz">
                <span class="cr-timing-tz-label">{{ t('common.timezone') }}:</span>
                <el-select v-model="form.timezone" filterable allow-create class="cr-w-220">
                  <el-option v-for="tz in timezoneOptions" :key="tz" :label="tz" :value="tz" />
                </el-select>
              </div>
            </div>

            <template v-if="timingEnabled">
              <div v-if="!timingDetailsExpanded" class="cr-timing-expand-row">
                <button
                  type="button"
                  class="cr-timing-legend-btn"
                  :aria-expanded="timingDetailsExpanded"
                  @click="timingDetailsExpanded = true"
                >
                  <span class="cr-timing-legend-icon">+</span>
                  <span>{{ t('schedule.timingDetails') }}</span>
                </button>
              </div>

              <fieldset v-else class="cr-timing-fieldset">
                <legend>
                  <button
                    type="button"
                    class="cr-timing-legend-btn"
                    :aria-expanded="timingDetailsExpanded"
                    @click="timingDetailsExpanded = false"
                  >
                    <span class="cr-timing-legend-icon">-</span>
                    <span>{{ t('schedule.timingDetails') }}</span>
                  </button>
                </legend>

                <!-- 年份（仅自定义模式） -->
                <template v-if="showYearsSection">
                  <div class="cr-timing-section-label">{{ t('schedule.years') }}</div>
                  <div class="cr-timing-section-content">
                    <label
                      v-for="item in yearCheckboxItems"
                      :key="item.value"
                      class="cr-timing-pill"
                      :class="{ 'is-checked': isTimingChecked('years', item.value) }"
                    >
                      <input
                        type="checkbox"
                        class="cr-timing-checkbox"
                        :checked="isTimingChecked('years', item.value)"
                        @change="toggleTimingValue('years', item.value)"
                      />
                      <span>{{ item.label }}</span>
                    </label>
                  </div>
                </template>

                <!-- 月份 -->
                <template v-if="showMonthsSection">
                  <div class="cr-timing-section-label">{{ t('schedule.months') }}</div>
                  <div class="cr-timing-section-content">
                    <label
                      v-for="item in monthCheckboxItems"
                      :key="item.value"
                      class="cr-timing-pill"
                      :class="{ 'is-checked': isTimingChecked('months', item.value) }"
                    >
                      <input
                        type="checkbox"
                        class="cr-timing-checkbox"
                        :checked="isTimingChecked('months', item.value)"
                        @change="toggleTimingValue('months', item.value)"
                      />
                      <span>{{ item.label }}</span>
                    </label>
                  </div>
                </template>

                <!-- 星期 -->
                <template v-if="showWeekdaysSection">
                  <div class="cr-timing-section-label">{{ t('schedule.weekdays') }}</div>
                  <div class="cr-timing-section-content">
                    <label
                      v-for="item in weekdayCheckboxItems"
                      :key="item.value"
                      class="cr-timing-pill"
                      :class="{ 'is-checked': isTimingChecked('weekdays', item.value) }"
                    >
                      <input
                        type="checkbox"
                        class="cr-timing-checkbox"
                        :checked="isTimingChecked('weekdays', item.value)"
                        @change="toggleTimingValue('weekdays', item.value)"
                      />
                      <span>{{ item.label }}</span>
                    </label>
                  </div>
                </template>

                <!-- 每月日期 -->
                <template v-if="showDaysSection">
                  <div class="cr-timing-section-label">{{ t('schedule.daysOfMonth') }}</div>
                  <div class="cr-timing-section-content">
                    <label
                      v-for="item in dayCheckboxItems"
                      :key="item.value"
                      class="cr-timing-pill"
                      :class="{ 'is-checked': isTimingChecked('days', item.value) }"
                    >
                      <input
                        type="checkbox"
                        class="cr-timing-checkbox"
                        :checked="isTimingChecked('days', item.value)"
                        @change="toggleTimingValue('days', item.value)"
                      />
                      <span>{{ item.label }}</span>
                    </label>
                  </div>
                </template>

                <!-- 小时 -->
                <template v-if="showHoursSection">
                  <div class="cr-timing-section-label">{{ t('schedule.hours') }}</div>
                  <div class="cr-timing-section-content">
                    <label
                      v-for="item in hourCheckboxItems"
                      :key="item.value"
                      class="cr-timing-pill"
                      :class="{ 'is-checked': isTimingChecked('hours', item.value) }"
                    >
                      <input
                        type="checkbox"
                        class="cr-timing-checkbox"
                        :checked="isTimingChecked('hours', item.value)"
                        @change="toggleTimingValue('hours', item.value)"
                      />
                      <span>{{ item.label }}</span>
                    </label>
                  </div>
                </template>

                <!-- 分钟 -->
                <div class="cr-timing-section-label">
                  <span>{{ t('schedule.minutes') }}</span>
                  <button
                    type="button"
                    class="cr-timing-toggle-link"
                    @click="showAllMinutes = !showAllMinutes"
                  >
                    ({{ showAllMinutes ? t('schedule.showLess') : t('schedule.showAll') }})
                  </button>
                </div>
                <div class="cr-timing-section-content">
                  <label
                    v-for="item in minuteCheckboxItems"
                    :key="item.value"
                    class="cr-timing-pill"
                    :class="{
                      'is-checked': isTimingChecked('minutes', item.value),
                      'is-plain': item.plain,
                    }"
                  >
                    <input
                      type="checkbox"
                      class="cr-timing-checkbox"
                      :checked="isTimingChecked('minutes', item.value)"
                      @change="toggleTimingValue('minutes', item.value)"
                    />
                    <span>{{ item.label }}</span>
                  </label>
                </div>

                <!-- 汇总展示 -->
                <div class="cr-timing-summary-block">
                  <div class="cr-timing-summary-label">{{ t('schedule.eventWillRun') }}</div>
                  <div class="cr-timing-summary-value">
                    {{ summarizeTiming(form.timing, store.locale, form.timezone) }}
                  </div>
                </div>
              </fieldset>
            </template>

            <div v-else class="cr-timing-summary-block">
              <div class="cr-timing-summary-label">{{ t('schedule.eventWillRun') }}</div>
              <div class="cr-timing-summary-value">
                {{ summarizeTiming(undefined, store.locale, form.timezone) }}
              </div>
            </div>

            <div class="cr-timing-caption">{{ t('schedule.timingHelp') }}</div>
          </div>
        </el-form-item>

        <!-- 动态插件参数 -->
        <el-divider content-position="left">{{ t('schedule.pluginParams') }}</el-divider>
        <el-form-item v-if="visiblePluginParams.length > 0">
          <div class="cr-event-params-list">
            <div v-for="param in visiblePluginParams" :key="param.id" class="cr-event-param-item">
              <template v-if="param.type === 'checkbox'">
                <el-checkbox
                  :model-value="Boolean(form.params[param.id])"
                  @update:model-value="(val: boolean) => (form.params[param.id] = val ? 1 : 0)"
                >
                  {{ formatPluginParamTitle(form.plugin, param.id, param.title, t) }}
                </el-checkbox>
              </template>
              <template v-else>
                <div class="cr-event-param-label">
                  {{ formatPluginParamTitle(form.plugin, param.id, param.title, t) }}
                </div>
                <el-input
                  v-if="param.type === 'text'"
                  v-model="form.params[param.id] as string"
                />
                <el-input
                  v-else-if="param.type === 'textarea'"
                  v-model="form.params[param.id] as string"
                  type="textarea"
                  :rows="param.rows || 6"
                />
                <el-select
                  v-else-if="param.type === 'select'"
                  v-model="form.params[param.id]"
                  class="cr-full-width"
                >
                  <el-option v-for="opt in param.items || []" :key="opt" :label="opt" :value="opt" />
                </el-select>
              </template>
            </div>
          </div>
        </el-form-item>
        <el-form-item v-else>
          <span class="cr-muted">{{ t('common.none') }}</span>
        </el-form-item>

        <!-- 并发、重试、队列、链式与资源限制 -->
        <el-divider content-position="left">{{ t('schedule.miscOptions') }}</el-divider>

        <el-form-item :label="t('schedule.maxChildren')">
          <el-input-number v-model="form.max_children" :min="0" />
        </el-form-item>
        <el-form-item :label="t('schedule.timeout')">
          <el-input-number v-model="form.timeout" :min="0" />
        </el-form-item>
        <el-form-item :label="t('schedule.retries')">
          <div class="cr-gap-8">
            <el-input-number v-model="form.retries" :min="0" />
            <span class="cr-muted">{{ t('schedule.retryDelay') }}:</span>
            <el-input-number v-model="form.retry_delay" :min="0" />
          </div>
        </el-form-item>

        <el-form-item :label="t('schedule.miscOptions')">
          <div class="cr-gap-8">
            <el-checkbox v-model="form.catch_up">{{ t('schedule.catchUp') }}</el-checkbox>
            <el-checkbox v-model="form.detached">{{ t('schedule.detached') }}</el-checkbox>
            <el-checkbox v-model="form.queue">{{ t('schedule.allowQueue') }}</el-checkbox>
          </div>
        </el-form-item>

        <el-form-item v-if="form.queue" :label="t('schedule.queueMax')">
          <el-input-number v-model="form.queue_max" :min="0" />
        </el-form-item>

        <el-form-item :label="t('schedule.chainSuccess')">
          <el-select v-model="form.chain" clearable class="cr-full-width">
            <el-option
              v-for="ev in otherEvents"
              :key="ev.id"
              :label="ev.title"
              :value="ev.id"
            />
          </el-select>
        </el-form-item>

        <el-form-item :label="t('schedule.chainError')">
          <el-select v-model="form.chain_error" clearable class="cr-full-width">
            <el-option
              v-for="ev in otherEvents"
              :key="ev.id"
              :label="ev.title"
              :value="ev.id"
            />
          </el-select>
        </el-form-item>

        <el-form-item :label="t('schedule.notifySuccess')">
          <el-input v-model="form.notify_success" placeholder="user@example.com" />
        </el-form-item>
        <el-form-item :label="t('schedule.notifyFail')">
          <el-input v-model="form.notify_fail" placeholder="user@example.com" />
        </el-form-item>
        <el-form-item :label="t('schedule.webHook')">
          <el-input v-model="form.web_hook" placeholder="https://..." />
        </el-form-item>

        <el-form-item :label="t('schedule.cpuLimit')">
          <div class="cr-gap-8">
            <el-input-number v-model="form.cpu_limit" :min="0" />
            <span class="cr-muted">{{ t('schedule.cpuSustain') }}:</span>
            <el-input-number v-model="form.cpu_sustain" :min="0" />
          </div>
        </el-form-item>

        <el-form-item :label="t('schedule.memLimit')">
          <div class="cr-gap-8">
            <el-input-number v-model="memoryLimitMB" :min="0" />
            <span class="cr-muted">{{ t('schedule.memSustain') }}:</span>
            <el-input-number v-model="form.memory_sustain" :min="0" />
          </div>
        </el-form-item>

        <el-form-item :label="t('schedule.logLimit')">
          <el-input-number v-model="logLimitMB" :min="0" />
        </el-form-item>

        <el-form-item v-if="isEditing" :label="t('schedule.timeMachine')">
          <el-date-picker
            v-model="resetCursorDate"
            type="datetime"
            value-format="X"
            :placeholder="t('schedule.timeMachineBtn')"
          />
        </el-form-item>

        <el-form-item :label="t('schedule.notes')">
          <el-input v-model="form.notes" type="textarea" :rows="3" />
        </el-form-item>

        <div class="cr-form-footer">
          <el-button @click="goBack">{{ t('common.cancel') }}</el-button>
          <el-button
            v-if="isEditing && store.hasPrivilege('delete_events')"
            :loading="deleting"
            @click="deleteCurrentEvent"
          >
            {{ t('schedule.deleteEvent') }}
          </el-button>
          <el-button
            v-if="isEditing && store.hasPrivilege('create_events')"
            @click="copyAsNew"
          >
            {{ t('schedule.copyEvent') }}
          </el-button>
          <el-button
            v-if="isEditing && store.hasPrivilege('run_events')"
            :loading="running"
            @click="runCurrentEvent"
          >
            {{ t('home.runNow') }}
          </el-button>
          <el-button type="primary" :loading="saving" @click="saveEvent">
            {{ t('common.save') }}
          </el-button>
        </div>
      </el-form>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { Clock } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import { formatCategoryTitle, formatPluginParamTitle, formatPluginTitle, summarizeTiming } from '../utils/format';
import type { EventItem, Timing } from '../types/api';

const route = useRoute();
const router = useRouter();
const store = useAppStore();
const { t } = useI18n();

const formRef = ref<FormInstance>();
const loadingPage = ref(false);
const saving = ref(false);
const running = ref(false);
const deleting = ref(false);
const timingPreset = ref('hourly');
const timingEnabled = ref(true);
const timingDetailsExpanded = ref(true);
const showAllMinutes = ref(false);
const resetCursorDate = ref('');

const editingId = computed(() =>
  typeof route.params.id === 'string' ? route.params.id : ''
);
const isEditing = computed(() => Boolean(editingId.value));
const copyFromId = computed(() =>
  typeof route.query.copy === 'string' ? route.query.copy : ''
);

const commonTimezones = [
  'Asia/Shanghai',
  'UTC',
  'Asia/Tokyo',
  'America/New_York',
  'America/Los_Angeles',
  'Europe/London',
];

const timezoneOptions = computed(() => {
  const zones = new Set<string>(commonTimezones);
  if (form.timezone) zones.add(form.timezone);
  const intlWithSupported = Intl as unknown as {
    supportedValuesOf?: (key: string) => string[];
  };
  if (typeof intlWithSupported.supportedValuesOf === 'function') {
    try {
      for (const tz of intlWithSupported.supportedValuesOf('timeZone')) {
        zones.add(tz);
      }
    } catch {
      // 忽略低版本浏览器不支持
    }
  }
  return Array.from(zones);
});

const curYear = new Date().getFullYear();

type TimingField = 'years' | 'months' | 'days' | 'weekdays' | 'hours' | 'minutes';

interface TimingOptionItem {
  value: number;
  label: string;
  plain?: boolean;
}

const showYearsSection = computed(() => timingPreset.value === 'custom');
const showMonthsSection = computed(
  () => timingPreset.value === 'custom' || timingPreset.value === 'yearly'
);
const showWeekdaysSection = computed(
  () => timingPreset.value === 'custom' || timingPreset.value === 'weekly'
);
const showDaysSection = computed(
  () =>
    timingPreset.value === 'custom' ||
    timingPreset.value === 'yearly' ||
    timingPreset.value === 'monthly'
);
const showHoursSection = computed(
  () =>
    timingPreset.value === 'custom' ||
    timingPreset.value === 'yearly' ||
    timingPreset.value === 'monthly' ||
    timingPreset.value === 'weekly' ||
    timingPreset.value === 'daily'
);

const yearCheckboxItems = computed<TimingOptionItem[]>(() => {
  const set = new Set<number>();
  for (let i = 0; i <= 10; i++) set.add(curYear + i);
  for (const y of form.timing.years) set.add(y);
  return Array.from(set)
    .sort((a, b) => a - b)
    .map((y) => ({ value: y, label: String(y) }));
});

const monthCheckboxItems = computed<TimingOptionItem[]>(() => {
  const isZh = store.locale === 'zh-CN';
  const labels = isZh
    ? ['1月', '2月', '3月', '4月', '5月', '6月', '7月', '8月', '9月', '10月', '11月', '12月']
    : [
        'January',
        'February',
        'March',
        'April',
        'May',
        'June',
        'July',
        'August',
        'September',
        'October',
        'November',
        'December',
      ];
  return labels.map((label, idx) => ({ value: idx + 1, label }));
});

const weekdayCheckboxItems = computed<TimingOptionItem[]>(() => {
  const isZh = store.locale === 'zh-CN';
  const labels = isZh
    ? ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']
    : ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
  return labels.map((label, idx) => ({ value: idx, label }));
});

const dayCheckboxItems = computed<TimingOptionItem[]>(() => {
  const isZh = store.locale === 'zh-CN';
  const suffixes = ['th', 'st', 'nd', 'rd', 'th', 'th', 'th', 'th', 'th', 'th'];
  const items: TimingOptionItem[] = [];
  for (let idx = 1; idx <= 31; idx++) {
    let label = String(idx);
    if (isZh) {
      label += '日';
    } else if (idx >= 11 && idx < 20) {
      label += 'th';
    } else {
      label += suffixes[idx % 10];
    }
    items.push({ value: idx, label });
  }
  return items;
});

const hourCheckboxItems = computed<TimingOptionItem[]>(() => {
  const isZh = store.locale === 'zh-CN';
  const items: TimingOptionItem[] = [];
  for (let idx = 0; idx < 24; idx++) {
    let label = '';
    if (isZh) {
      label = idx + '时';
    } else {
      const suffix = idx >= 12 ? 'PM' : 'AM';
      label = (idx % 12 || 12) + suffix;
    }
    items.push({ value: idx, label });
  }
  return items;
});

const minuteCheckboxItems = computed<TimingOptionItem[]>(() => {
  const set = new Set<number>();
  const step = showAllMinutes.value ? 1 : 5;
  for (let idx = 0; idx < 60; idx += step) {
    set.add(idx);
  }
  for (const m of form.timing.minutes) {
    if (m >= 0 && m < 60) set.add(m);
  }
  return Array.from(set)
    .sort((a, b) => a - b)
    .map((m) => ({
      value: m,
      label: ':' + (m < 10 ? '0' : '') + m,
      plain: m % 5 !== 0,
    }));
});

const rules = computed<FormRules>(() => ({
  title: [{ required: true, message: t('schedule.eventTitle'), trigger: 'blur' }],
  category: [{ required: true, message: t('common.category'), trigger: 'change' }],
  plugin: [{ required: true, message: t('common.plugin'), trigger: 'change' }],
}));

const form = reactive<{
  title: string;
  enabled: boolean;
  category: string;
  plugin: string;
  timezone: string;
  timing: Required<Timing>;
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
}>({
  title: '',
  enabled: true,
  category: 'general',
  plugin: 'shellplug',
  timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Shanghai',
  timing: {
    years: [],
    months: [],
    days: [],
    weekdays: [],
    hours: [],
    minutes: [0],
  },
  params: {},
  max_children: 1,
  timeout: 3600,
  retries: 0,
  retry_delay: 0,
  catch_up: false,
  detached: false,
  queue: false,
  queue_max: 1000,
  chain: '',
  chain_error: '',
  notify_success: '',
  notify_fail: '',
  web_hook: '',
  cpu_limit: 0,
  cpu_sustain: 0,
  memory_limit: 0,
  memory_sustain: 0,
  log_max_size: 0,
  notes: '',
});

const memoryLimitMB = computed({
  get: () => Math.round((form.memory_limit || 0) / (1024 * 1024)),
  set: (v: number) => {
    form.memory_limit = (v || 0) * 1024 * 1024;
  },
});

const logLimitMB = computed({
  get: () => Math.round((form.log_max_size || 0) / (1024 * 1024)),
  set: (v: number) => {
    form.log_max_size = (v || 0) * 1024 * 1024;
  },
});

const selectedPlugin = computed(() => store.plugins.find((p) => p.id === form.plugin) || null);
const visiblePluginParams = computed(() =>
  selectedPlugin.value && Array.isArray(selectedPlugin.value.params)
    ? selectedPlugin.value.params.filter((p) => p.type !== 'hidden')
    : []
);
const otherEvents = computed(() => store.schedule.filter((e) => e.id !== editingId.value));

function onPluginChange() {
  const plug = selectedPlugin.value;
  if (!plug) return;
  const nextParams: Record<string, unknown> = {};
  for (const p of plug.params) {
    nextParams[p.id] = p.value;
  }
  form.params = nextParams;
}

function getNowInTimezone(tz: string): {
  year: number;
  month: number;
  day: number;
  weekday: number;
  hour: number;
} {
  const now = new Date();
  let year = now.getFullYear();
  let month = now.getMonth() + 1;
  let day = now.getDate();
  let weekday = now.getDay();
  let hour = now.getHours();

  if (tz) {
    try {
      const fmt = new Intl.DateTimeFormat('en-US', {
        timeZone: tz,
        year: 'numeric',
        month: 'numeric',
        day: 'numeric',
        weekday: 'short',
        hour: 'numeric',
        hour12: false,
      });
      const wMap: Record<string, number> = {
        Sun: 0,
        Mon: 1,
        Tue: 2,
        Wed: 3,
        Thu: 4,
        Fri: 5,
        Sat: 6,
      };
      for (const pt of fmt.formatToParts(now)) {
        if (pt.type === 'year') year = parseInt(pt.value, 10);
        else if (pt.type === 'month') month = parseInt(pt.value, 10);
        else if (pt.type === 'day') day = parseInt(pt.value, 10);
        else if (pt.type === 'weekday' && pt.value in wMap) weekday = wMap[pt.value];
        else if (pt.type === 'hour') hour = parseInt(pt.value, 10) % 24;
      }
    } catch {
      // 回退本地时区
    }
  }
  return { year, month, day, weekday, hour };
}

function detectTimingPreset(timing: Timing | undefined): string {
  if (!timing) return 'demand';
  if (timing.years && timing.years.length) return 'custom';
  if (timing.months && timing.months.length && timing.weekdays && timing.weekdays.length) {
    return 'custom';
  }
  if (timing.days && timing.days.length && timing.weekdays && timing.weekdays.length) {
    return 'custom';
  }
  if (timing.months && timing.months.length) return 'yearly';
  if (timing.weekdays && timing.weekdays.length) return 'weekly';
  if (timing.days && timing.days.length) return 'monthly';
  if (timing.hours && timing.hours.length) return 'daily';
  return 'hourly';
}

function isTimingChecked(field: TimingField, value: number): boolean {
  return form.timing[field].indexOf(value) > -1;
}

function toggleTimingValue(field: TimingField, value: number) {
  const list = form.timing[field];
  const idx = list.indexOf(value);
  if (idx > -1) {
    list.splice(idx, 1);
  } else {
    list.push(value);
    list.sort((a, b) => a - b);
  }
}

function applyTimingPreset(preset: string) {
  if (preset === 'demand') {
    timingEnabled.value = false;
    return;
  }
  timingEnabled.value = true;
  const nowParts = getNowInTimezone(form.timezone);

  if (preset === 'yearly') {
    form.timing.years = [];
    form.timing.weekdays = [];
    if (!form.timing.months.length) form.timing.months = [nowParts.month];
    if (!form.timing.days.length) form.timing.days = [nowParts.day];
    if (!form.timing.hours.length) form.timing.hours = [nowParts.hour];
  } else if (preset === 'weekly') {
    form.timing.years = [];
    form.timing.months = [];
    form.timing.days = [];
    if (!form.timing.weekdays.length) form.timing.weekdays = [nowParts.weekday];
    if (!form.timing.hours.length) form.timing.hours = [nowParts.hour];
  } else if (preset === 'monthly') {
    form.timing.years = [];
    form.timing.months = [];
    form.timing.weekdays = [];
    if (!form.timing.days.length) form.timing.days = [nowParts.day];
    if (!form.timing.hours.length) form.timing.hours = [nowParts.hour];
  } else if (preset === 'daily') {
    form.timing.years = [];
    form.timing.months = [];
    form.timing.weekdays = [];
    form.timing.days = [];
    if (!form.timing.hours.length) form.timing.hours = [nowParts.hour];
  } else if (preset === 'hourly') {
    form.timing.years = [];
    form.timing.months = [];
    form.timing.weekdays = [];
    form.timing.days = [];
    form.timing.hours = [];
  }

  if (!form.timing.minutes.length) {
    form.timing.minutes = [0];
  }
  timingDetailsExpanded.value = true;
}

function applyToday2150() {
  const nowParts = getNowInTimezone(form.timezone);
  timingEnabled.value = true;
  timingPreset.value = 'custom';
  timingDetailsExpanded.value = true;
  form.timing = {
    years: [nowParts.year],
    months: [nowParts.month],
    days: [nowParts.day],
    weekdays: [],
    hours: [21],
    minutes: [50],
  };
}

async function openCrontabImport() {
  try {
    const res = await ElMessageBox.prompt(t('schedule.crontabPrompt'), t('schedule.importCrontab'), {
      inputPlaceholder: t('schedule.crontabPlaceholder'),
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    });
    const expr = (res.value || '').trim();
    if (!expr) return;
    const parsed = await api.parseCrontab(expr);
    timingEnabled.value = true;
    timingDetailsExpanded.value = true;
    form.timing = {
      years: parsed.timing.years || [],
      months: parsed.timing.months || [],
      days: parsed.timing.days || [],
      weekdays: parsed.timing.weekdays || [],
      hours: parsed.timing.hours || [],
      minutes: parsed.timing.minutes || [],
    };
    timingPreset.value = detectTimingPreset(form.timing);
    ElMessage.success(t('schedule.crontabImported'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) {
      ElMessage.error(err.message);
    }
  }
}

function resetFormDefaults() {
  resetCursorDate.value = '';
  form.title = '';
  form.enabled = true;
  form.category = store.categories.length > 0 ? store.categories[0].id : 'general';
  form.plugin = store.plugins.length > 0 ? store.plugins[0].id : 'shellplug';
  form.timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Shanghai';
  form.max_children = 1;
  form.timeout = 3600;
  form.retries = 0;
  form.retry_delay = 0;
  form.catch_up = false;
  form.detached = false;
  form.queue = false;
  form.queue_max = 1000;
  form.chain = '';
  form.chain_error = '';
  form.notify_success = '';
  form.notify_fail = '';
  form.web_hook = '';
  form.cpu_limit = 0;
  form.cpu_sustain = 0;
  form.memory_limit = 0;
  form.memory_sustain = 0;
  form.log_max_size = 0;
  form.notes = '';
  timingPreset.value = 'hourly';
  form.timing = { years: [], months: [], days: [], weekdays: [], hours: [], minutes: [0] };
  applyTimingPreset('hourly');
  showAllMinutes.value = false;
  timingDetailsExpanded.value = true;
  onPluginChange();
}

function populateFromEvent(ev: EventItem, asCopy: boolean) {
  resetCursorDate.value = '';
  form.title = asCopy ? ev.title + ' (Copy)' : ev.title;
  form.enabled = ev.enabled;
  form.category = ev.category;
  form.plugin = ev.plugin;
  form.timezone = ev.timezone || 'Asia/Shanghai';
  form.max_children = ev.max_children;
  form.timeout = ev.timeout;
  form.retries = ev.retries;
  form.retry_delay = ev.retry_delay;
  form.catch_up = ev.catch_up;
  form.detached = ev.detached;
  form.queue = ev.queue;
  form.queue_max = ev.queue_max;
  form.chain = ev.chain || '';
  form.chain_error = ev.chain_error || '';
  form.notify_success = ev.notify_success || '';
  form.notify_fail = ev.notify_fail || '';
  form.web_hook = ev.web_hook || '';
  form.cpu_limit = ev.cpu_limit || 0;
  form.cpu_sustain = ev.cpu_sustain || 0;
  form.memory_limit = ev.memory_limit || 0;
  form.memory_sustain = ev.memory_sustain || 0;
  form.log_max_size = ev.log_max_size || 0;
  form.notes = ev.notes || '';
  showAllMinutes.value = false;
  timingDetailsExpanded.value = true;

  if (ev.timing) {
    timingEnabled.value = true;
    form.timing = {
      years: ev.timing.years ? [...ev.timing.years] : [],
      months: ev.timing.months ? [...ev.timing.months] : [],
      days: ev.timing.days ? [...ev.timing.days] : [],
      weekdays: ev.timing.weekdays ? [...ev.timing.weekdays] : [],
      hours: ev.timing.hours ? [...ev.timing.hours] : [],
      minutes: ev.timing.minutes ? [...ev.timing.minutes] : [],
    };
    timingPreset.value = detectTimingPreset(form.timing);
  } else {
    timingEnabled.value = false;
    timingPreset.value = 'demand';
  }

  onPluginChange();
  form.params = Object.assign({}, form.params, ev.params || {});
}

async function initForm() {
  const targetId = editingId.value || copyFromId.value;
  if (!targetId) {
    store.consumeEventCopyDraft();
    resetFormDefaults();
    return;
  }

  if (copyFromId.value) {
    const draft = store.consumeEventCopyDraft();
    if (draft) {
      populateFromEvent(draft as EventItem, true);
      return;
    }
  }

  const localFound = store.schedule.find((e) => e.id === targetId);
  if (localFound) {
    populateFromEvent(localFound, Boolean(copyFromId.value));
    return;
  }

  loadingPage.value = true;
  try {
    const resp = await api.getEvent(targetId);
    populateFromEvent(resp.event, Boolean(copyFromId.value));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
    await router.replace('/schedule');
  } finally {
    loadingPage.value = false;
  }
}

function buildEventPayload(): Partial<EventItem> {
  return {
    title: form.title.trim(),
    enabled: form.enabled,
    category: form.category,
    plugin: form.plugin,
    timezone: form.timezone,
    timing: timingEnabled.value
      ? {
          years: [...form.timing.years],
          months: [...form.timing.months],
          days: [...form.timing.days],
          weekdays: [...form.timing.weekdays],
          hours: [...form.timing.hours],
          minutes: [...form.timing.minutes],
        }
      : null,
    params: JSON.parse(JSON.stringify(form.params || {})),
    max_children: form.max_children,
    timeout: form.timeout,
    retries: form.retries,
    retry_delay: form.retry_delay,
    catch_up: form.catch_up,
    detached: form.detached,
    queue: form.queue,
    queue_max: form.queue_max,
    chain: form.chain,
    chain_error: form.chain_error,
    notify_success: form.notify_success,
    notify_fail: form.notify_fail,
    web_hook: form.web_hook,
    cpu_limit: form.cpu_limit,
    cpu_sustain: form.cpu_sustain,
    memory_limit: form.memory_limit,
    memory_sustain: form.memory_sustain,
    log_max_size: form.log_max_size,
    notes: form.notes,
  };
}

function copyAsNew() {
  if (!editingId.value) return;
  store.setEventCopyDraft(buildEventPayload());
  router.push({ path: '/schedule/new', query: { copy: editingId.value } });
}

async function runCurrentEvent() {
  if (!editingId.value) return;
  if (formRef.value) {
    const valid = await formRef.value.validate().catch(() => false);
    if (!valid) return;
  }

  const eventTitle = form.title.trim() || editingId.value;
  try {
    await ElMessageBox.confirm(
      t('schedule.runConfirmUnsaved', { title: eventTitle }),
      t('common.confirm'),
      { type: 'info' }
    );
  } catch {
    return;
  }

  running.value = true;
  try {
    const base = buildEventPayload();
    const runPayload: Partial<EventItem> = {
      plugin: base.plugin,
      timezone: base.timezone,
      timing: base.timing,
      params: base.params,
      timeout: base.timeout,
      retries: base.retries,
      retry_delay: base.retry_delay,
      chain: base.chain,
      chain_error: base.chain_error,
      notify_success: base.notify_success,
      notify_fail: base.notify_fail,
      web_hook: base.web_hook,
      cpu_limit: base.cpu_limit,
      cpu_sustain: base.cpu_sustain,
      memory_limit: base.memory_limit,
      memory_sustain: base.memory_sustain,
      log_max_size: base.log_max_size,
      notes: base.notes,
    };
    const res = await api.runEvent(editingId.value, runPayload);
    if (res.ids && res.ids.length > 0) {
      ElMessage.success(t('common.success') + ': ' + res.ids[0]);
      await router.push('/jobs/' + encodeURIComponent(res.ids[0]));
    } else {
      ElMessage.success(t('home.eventQueues') + ': ' + res.queue);
    }
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) {
      ElMessage.error(err.message);
    }
  } finally {
    running.value = false;
  }
}

async function deleteCurrentEvent() {
  if (!editingId.value) return;
  const hasActive = Object.values(store.activeJobs).some((j) => j.event === editingId.value);
  if (hasActive) {
    ElMessage.error(t('schedule.cannotDeleteActiveEvent'));
    return;
  }

  const eventTitle = form.title.trim() || editingId.value;
  let confirmMsg = t('schedule.deleteConfirm', { title: eventTitle });
  if (form.queue && store.eventQueue && store.eventQueue[editingId.value]) {
    confirmMsg += t('schedule.deleteQueueWarning');
  }

  try {
    await ElMessageBox.confirm(confirmMsg, t('common.confirm'), { type: 'warning' });
  } catch {
    return;
  }

  deleting.value = true;
  try {
    await api.deleteEvent(editingId.value);
    await store.refreshAll();
    ElMessage.success(t('common.success'));
    await router.push('/schedule');
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) {
      ElMessage.error(err.message);
    }
  } finally {
    deleting.value = false;
  }
}

function goHistory() {
  if (!editingId.value) return;
  router.push({ path: '/history', query: { event: editingId.value } });
}

function goBack() {
  router.push('/schedule');
}

async function saveEvent() {
  if (formRef.value) {
    const valid = await formRef.value.validate().catch(() => false);
    if (!valid) return;
  }
  if (!form.title.trim()) {
    ElMessage.warning(t('schedule.eventTitle'));
    return;
  }

  saving.value = true;
  try {
    const payload: Partial<EventItem> & { reset_cursor?: number } = buildEventPayload();

    if (isEditing.value) {
      if (resetCursorDate.value) {
        payload.reset_cursor = parseInt(resetCursorDate.value, 10);
      }
      await api.updateEvent(editingId.value, payload);
    } else {
      await api.createEvent(payload);
    }
    await store.refreshAll();
    ElMessage.success(t('common.success'));
    await router.push('/schedule');
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  } finally {
    saving.value = false;
  }
}

onMounted(initForm);
watch(
  () => [route.params.id, route.query.copy],
  () => {
    initForm();
  }
);
</script>
