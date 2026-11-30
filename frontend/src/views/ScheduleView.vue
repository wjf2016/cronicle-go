<template>
  <div>
    <section class="cr-card">
      <div class="cr-section-header">
        <h2 class="cr-section-title">
          {{ t('schedule.title') }} ({{ filteredEvents.length }})
        </h2>
        <div class="cr-toolbar">
          <el-input
            v-model="filterKeyword"
            :placeholder="t('home.filterKeyword')"
            clearable
            class="cr-w-180" />
          <el-select
            v-model="filterCategory"
            clearable
            :placeholder="t('home.allCategories')"
            class="cr-w-140">
            <el-option
              v-for="c in store.categories"
              :key="c.id"
              :label="formatCategoryTitle(c.id, c.title, t)"
              :value="c.id" />
          </el-select>
          <el-select
            v-model="filterPlugin"
            clearable
            :placeholder="t('home.allPlugins')"
            class="cr-w-140">
            <el-option
              v-for="p in store.plugins"
              :key="p.id"
              :label="formatPluginTitle(p.id, p.title, t)"
              :value="p.id" />
          </el-select>
          <el-button
            v-if="store.hasPrivilege('create_events')"
            type="primary"
            @click="goCreate">
            {{ t('schedule.addEvent') }}
          </el-button>
        </div>
      </div>

      <div
        class="cr-table-wrapper"
        tabindex="0"
        role="region"
        :aria-label="t('schedule.title')">
        <el-table :data="filteredEvents" row-key="id" stripe>
          <el-table-column :label="t('schedule.eventTitle')" min-width="200">
            <template #default="{ row }">
              <router-link :to="'/schedule/' + row.id + '/edit'">{{
                row.title
              }}</router-link>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.category')" width="130">
            <template #default="{ row }">{{
              categoryTitle(row.category)
            }}</template>
          </el-table-column>
          <el-table-column :label="t('common.plugin')" width="130">
            <template #default="{ row }">{{
              pluginTitle(row.plugin)
            }}</template>
          </el-table-column>
          <el-table-column :label="t('schedule.timingLabel')" min-width="190">
            <template #default="{ row }">{{
              summarizeTiming(row.timing, store.locale)
            }}</template>
          </el-table-column>
          <el-table-column :label="t('common.status')" width="100">
            <template #default="{ row }">
              <el-tag :type="row.enabled ? 'success' : 'info'" size="small">
                {{ row.enabled ? t('common.enabled') : t('common.disabled') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('schedule.lastStatus')" width="110">
            <template #default="{ row }">
              <el-tag
                v-if="lastCode(row.id) !== undefined"
                :type="lastCode(row.id) === 0 ? 'success' : 'danger'"
                size="small">
                {{
                  lastCode(row.id) === 0
                    ? t('common.success')
                    : t('common.failed')
                }}
              </el-tag>
              <span v-else class="cr-muted">--</span>
            </template>
          </el-table-column>
          <el-table-column
            :label="t('common.actions')"
            width="400"
            fixed="right">
            <template #default="{ row }">
              <div class="cr-gap-8">
                <el-button
                  v-if="store.hasPrivilege('run_events')"
                  size="small"
                  type="primary"
                  plain
                  @click="runNow(row)">
                  {{ t('home.runNow') }}
                </el-button>
                <el-button
                  v-if="store.hasPrivilege('edit_events')"
                  size="small"
                  @click="goEdit(row.id)">
                  {{ t('common.edit') }}
                </el-button>
                <el-button
                  v-if="store.hasPrivilege('create_events')"
                  size="small"
                  @click="goCopy(row.id)">
                  {{ t('common.copy') }}
                </el-button>
                <el-button size="small" @click="goHistory(row.id)">
                  {{ t('schedule.history') }}
                </el-button>
                <el-button
                  v-if="store.hasPrivilege('delete_events')"
                  size="small"
                  type="danger"
                  plain
                  @click="deleteEvent(row)">
                  {{ t('common.delete') }}
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, ref, watch } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useI18n } from 'vue-i18n';
  import { ElMessage, ElMessageBox } from 'element-plus';
  import { useAppStore } from '../stores/app';
  import { api } from '../api/client';
  import { formatCategoryTitle, formatPluginTitle, summarizeTiming } from '../utils/format';
  import type { EventItem } from '../types/api';

  const route = useRoute();
  const router = useRouter();
  const store = useAppStore();
  const { t } = useI18n();

  const filterKeyword = ref('');
  const filterCategory = ref('');
  const filterPlugin = ref('');

  const filteredEvents = computed(() => {
    const kw = filterKeyword.value.trim().toLowerCase();
    return store.schedule.filter((ev) => {
      if (kw && !ev.title.toLowerCase().includes(kw)) return false;
      if (filterCategory.value && ev.category !== filterCategory.value)
        return false;
      if (filterPlugin.value && ev.plugin !== filterPlugin.value) return false;
      return true;
    });
  });

  function categoryTitle(id: string) {
    const c = store.categories.find((x) => x.id === id);
    return formatCategoryTitle(id, c ? c.title : id, t);
  }

  function pluginTitle(id: string) {
    const p = store.plugins.find((x) => x.id === id);
    return formatPluginTitle(id, p ? p.title : id, t);
  }

  function lastCode(eventId: string): number | undefined {
    if (!store.state.job_codes) return undefined;
    return store.state.job_codes[eventId];
  }

  function goCreate() {
    router.push('/schedule/new');
  }

  function goEdit(eventId: string) {
    router.push('/schedule/' + encodeURIComponent(eventId) + '/edit');
  }

  function goCopy(eventId: string) {
    store.consumeEventCopyDraft();
    router.push({ path: '/schedule/new', query: { copy: eventId } });
  }

  function goHistory(eventId: string) {
    router.push({ path: '/history', query: { event: eventId } });
  }

  async function runNow(ev: EventItem) {
    try {
      await ElMessageBox.confirm(
        t('schedule.runConfirm', { title: ev.title }),
        t('common.confirm'),
        {
          type: 'info',
        },
      );
      const res = await api.runEvent(ev.id);
      if (res.ids && res.ids.length > 0) {
        ElMessage.success(t('common.success') + ': ' + res.ids[0]);
        await router.push('/jobs/' + encodeURIComponent(res.ids[0]));
      } else {
        ElMessage.success(t('home.eventQueues') + ': ' + res.queue);
      }
    } catch (err) {
      if (err !== 'cancel' && err instanceof Error)
        ElMessage.error(err.message);
    }
  }

  async function deleteEvent(ev: EventItem) {
    try {
      await ElMessageBox.confirm(
        t('schedule.deleteConfirm', { title: ev.title }),
        t('common.confirm'),
        {
          type: 'warning',
        },
      );
      await api.deleteEvent(ev.id);
      await store.refreshAll();
      ElMessage.success(t('common.success'));
    } catch (err) {
      if (err !== 'cancel' && err instanceof Error)
        ElMessage.error(err.message);
    }
  }

  function redirectLegacyEditQuery() {
    const editId = typeof route.query.edit === 'string' ? route.query.edit : '';
    if (editId) {
      router.replace('/schedule/' + encodeURIComponent(editId) + '/edit');
    }
  }

  onMounted(redirectLegacyEditQuery);
  watch(() => route.query.edit, redirectLegacyEditQuery);
</script>
