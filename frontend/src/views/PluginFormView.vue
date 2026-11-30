<template>
  <div v-loading="loadingPage">
    <section class="cr-card cr-form-page">
      <div class="cr-section-header">
        <div class="cr-gap-8">
          <el-button @click="goBack">{{ t('common.back') }}</el-button>
          <h2 class="cr-section-title">
            {{
              isEditing
                ? plugForm.builtin
                  ? t('admin.viewPlugin')
                  : t('admin.editPlugin')
                : t('admin.addPlugin')
            }}
          </h2>
          <el-tag v-if="plugForm.builtin" size="small">{{
            t('admin.builtinTag')
          }}</el-tag>
          <el-tag v-if="plugForm.builtin" type="info" size="small">{{
            t('admin.readonlyTag')
          }}</el-tag>
        </div>
        <div v-if="!plugForm.builtin" class="cr-gap-8">
          <el-button @click="goBack">{{ t('common.cancel') }}</el-button>
          <el-button type="primary" :loading="saving" @click="savePlugin">
            {{ t('common.save') }}
          </el-button>
        </div>
      </div>

      <el-form :model="plugForm" :disabled="plugForm.builtin" label-width="110px">
        <el-form-item :label="t('common.title')" required>
          <el-input v-model="plugForm.title" />
        </el-form-item>

        <el-form-item :label="t('common.enabled')">
          <el-switch v-model="plugForm.enabled" />
        </el-form-item>

        <el-form-item :label="t('admin.command')" required>
          <el-input v-model="plugForm.command" :disabled="plugForm.builtin" />
        </el-form-item>

        <el-form-item :label="t('admin.cwd')">
          <el-input v-model="plugForm.cwd" />
        </el-form-item>

        <el-form-item :label="t('admin.paramsDef')">
          <div class="cr-param-list">
            <div
              v-for="(p, idx) in plugForm.params"
              :key="idx"
              class="cr-param-card">
              <div class="cr-param-index">
                <span class="cr-param-index-badge">#{{ idx + 1 }}</span>
              </div>
              <div class="cr-param-body">
                <div class="cr-param-row">
                  <el-input
                    v-model="p.id"
                    :disabled="plugForm.builtin"
                    :placeholder="t('admin.paramId')"
                    class="cr-param-id" />
                  <el-select
                    v-model="p.type"
                    :disabled="plugForm.builtin"
                    class="cr-param-type"
                    @change="onParamTypeChange(p)">
                    <el-option :label="t('admin.paramTypeText')" value="text" />
                    <el-option
                      :label="t('admin.paramTypeTextarea')"
                      value="textarea" />
                    <el-option
                      :label="t('admin.paramTypeCheckbox')"
                      value="checkbox" />
                    <el-option
                      :label="t('admin.paramTypeSelect')"
                      value="select" />
                    <el-option
                      :label="t('admin.paramTypeHidden')"
                      value="hidden" />
                  </el-select>
                  <el-input
                    v-model="p.title"
                    :placeholder="t('admin.paramLabel')"
                    class="cr-param-title" />
                </div>

                <div class="cr-param-extra">
                  <template v-if="p.type === 'text'">
                    <div class="cr-param-field cr-param-field-grow">
                      <span class="cr-param-label">{{
                        t('admin.paramDefaultValue')
                      }}</span>
                      <el-input
                        v-model="p.value as string"
                        :placeholder="t('admin.paramDefaultValue')" />
                    </div>
                    <div class="cr-param-field cr-param-field-sm">
                      <span class="cr-param-label">{{
                        t('admin.paramTextSize')
                      }}</span>
                      <el-input-number
                        v-model="p.size"
                        :min="1"
                        :max="40"
                        controls-position="right" />
                    </div>
                  </template>

                  <template v-else-if="p.type === 'textarea'">
                    <div class="cr-param-field cr-param-field-grow">
                      <span class="cr-param-label">{{
                        t('admin.paramDefaultText')
                      }}</span>
                      <el-input
                        v-model="p.value as string"
                        type="textarea"
                        :autosize="{ minRows: 3, maxRows: 8 }"
                        :placeholder="t('admin.paramDefaultText')" />
                    </div>
                    <div class="cr-param-field cr-param-field-sm">
                      <span class="cr-param-label">{{
                        t('admin.paramRows')
                      }}</span>
                      <el-input-number
                        v-model="p.rows"
                        :min="1"
                        :max="50"
                        controls-position="right" />
                    </div>
                  </template>

                  <template v-else-if="p.type === 'checkbox'">
                    <div class="cr-param-field cr-param-field-sm">
                      <span class="cr-param-label">{{
                        t('admin.paramDefaultState')
                      }}</span>
                      <el-select v-model="p.value">
                        <el-option
                          :label="t('admin.paramUnchecked')"
                          :value="0" />
                        <el-option
                          :label="t('admin.paramChecked')"
                          :value="1" />
                      </el-select>
                    </div>
                  </template>

                  <template v-else-if="p.type === 'select'">
                    <div class="cr-param-field cr-param-field-grow">
                      <span class="cr-param-label">{{
                        t('admin.paramSelectItems')
                      }}</span>
                      <el-input
                        v-model="p._itemsText"
                        :disabled="plugForm.builtin"
                        placeholder="item1, item2, item3"
                        @change="syncSelectItems(p)" />
                    </div>
                    <div class="cr-param-field cr-param-field-sm">
                      <span class="cr-param-label">{{
                        t('admin.paramSelectDefault')
                      }}</span>
                      <el-input
                        v-model="p.value as string"
                        :placeholder="t('admin.paramSelectDefault')" />
                    </div>
                  </template>

                  <template v-else-if="p.type === 'hidden'">
                    <div class="cr-param-field cr-param-field-grow">
                      <span class="cr-param-label">{{
                        t('admin.paramHiddenValue')
                      }}</span>
                      <el-input
                        v-model="p.value as string"
                        :placeholder="t('admin.paramHiddenValue')" />
                    </div>
                  </template>
                </div>
              </div>

              <div v-if="!plugForm.builtin" class="cr-param-actions">
                <el-button
                  type="danger"
                  plain
                  size="small"
                  class="cr-param-del"
                  @click="plugForm.params.splice(idx, 1)">
                  {{ t('common.delete') }}
                </el-button>
              </div>
            </div>
            <div v-if="!plugForm.builtin">
              <el-button size="small" @click="addPlugParam">{{
                t('admin.addParam')
              }}</el-button>
            </div>
          </div>
        </el-form-item>

        <div v-if="!plugForm.builtin" class="cr-form-footer">
          <el-button @click="goBack">{{ t('common.cancel') }}</el-button>
          <el-button v-if="isEditing" @click="copyPlugin">
            {{ t('common.copy') }}
          </el-button>
          <el-button
            v-if="isEditing"
            type="danger"
            plain
            :loading="deleting"
            @click="deletePlugin">
            {{ t('common.delete') }}
          </el-button>
          <el-button type="primary" :loading="saving" @click="savePlugin">
            {{ t('common.save') }}
          </el-button>
        </div>
      </el-form>
      <div v-if="plugForm.builtin" class="cr-form-footer">
        <el-button @click="goBack">{{ t('common.back') }}</el-button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, reactive, ref, watch } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useI18n } from 'vue-i18n';
  import { ElMessage, ElMessageBox } from 'element-plus';
  import { useAppStore } from '../stores/app';
  import { api } from '../api/client';
  import { formatPluginParamTitle, formatPluginTitle } from '../utils/format';
  import type { Plugin, PluginParam } from '../types/api';

  interface EditablePluginParam extends PluginParam {
    _itemsText: string;
  }

  const route = useRoute();
  const router = useRouter();
  const store = useAppStore();
  const { t } = useI18n();

  const loadingPage = ref(false);
  const saving = ref(false);
  const deleting = ref(false);

  const editingId = computed(() =>
    typeof route.params.id === 'string' ? route.params.id : '',
  );
  const copyFromId = computed(() =>
    typeof route.query.copy === 'string' ? route.query.copy : '',
  );
  const isEditing = computed(() => Boolean(editingId.value));

  const plugForm = reactive<{
    title: string;
    enabled: boolean;
    command: string;
    builtin: boolean;
    cwd: string;
    params: EditablePluginParam[];
  }>({
    title: '',
    enabled: true,
    command: '',
    builtin: false,
    cwd: '',
    params: [],
  });

  function toEditableParam(pluginId: string, builtin: boolean, raw: PluginParam): EditablePluginParam {
    const items = Array.isArray(raw.items) ? [...raw.items] : [];
    let value: string | number | boolean =
      raw.value !== undefined && raw.value !== null ? raw.value : '';
    if (raw.type === 'checkbox') {
      value =
        value === true || value === 1 || value === '1' || value === 'true'
          ? 1
          : 0;
    } else {
      value = String(value);
    }
    const displayTitle = builtin
      ? formatPluginParamTitle(pluginId, raw.id, raw.title, t)
      : raw.title || '';
    return {
      id: raw.id || '',
      type: raw.type || 'text',
      title: displayTitle,
      value,
      size: raw.size || 20,
      rows: raw.rows || 5,
      items,
      _itemsText: items.join(', '),
    };
  }

  function applyPlugin(plug: Plugin, asCopy = false) {
    plugForm.title = asCopy
      ? plug.title + ' (Copy)'
      : plug.builtin
        ? formatPluginTitle(plug.id, plug.title, t)
        : plug.title;
    plugForm.enabled = plug.enabled;
    plugForm.command = plug.command;
    plugForm.builtin = asCopy ? false : plug.builtin;
    plugForm.cwd = plug.cwd || '';
    plugForm.params = (plug.params || []).map((raw) =>
      toEditableParam(plug.id, plug.builtin && !asCopy, raw),
    );
  }

  function resetDefaults() {
    plugForm.title = '';
    plugForm.enabled = true;
    plugForm.command = '';
    plugForm.builtin = false;
    plugForm.cwd = '';
    plugForm.params = [];
  }

  async function initForm() {
    const targetId = editingId.value || copyFromId.value;
    if (!targetId) {
      resetDefaults();
      return;
    }

    const asCopy = !editingId.value && Boolean(copyFromId.value);
    const localFound = store.plugins.find((p) => p.id === targetId);
    if (localFound) {
      applyPlugin(localFound, asCopy);
      return;
    }

    loadingPage.value = true;
    try {
      const resp = await api.listPlugins();
      const found = (resp.rows || []).find((p) => p.id === targetId);
      if (!found) {
        ElMessage.error(t('admin.pluginNotFound'));
        await goBack();
        return;
      }
      applyPlugin(found, asCopy);
    } catch (err) {
      if (err instanceof Error) ElMessage.error(err.message);
      await goBack();
    } finally {
      loadingPage.value = false;
    }
  }

  function addPlugParam() {
    plugForm.params.push({
      id: '',
      type: 'text',
      title: '',
      value: '',
      size: 20,
      rows: 5,
      items: [],
      _itemsText: '',
    });
  }

  function parseSelectItems(text: string): string[] {
    return (text || '')
      .split(/[,，]\s*/)
      .map((s) => s.trim())
      .filter((s) => s.length > 0);
  }

  function syncSelectItems(p: EditablePluginParam) {
    p.items = parseSelectItems(p._itemsText);
  }

  function onParamTypeChange(p: EditablePluginParam) {
    if (p.type === 'checkbox') {
      p.value =
        p.value === true ||
        p.value === 1 ||
        p.value === '1' ||
        p.value === 'true'
          ? 1
          : 0;
    } else if (p.type === 'textarea') {
      p.rows = p.rows && p.rows > 0 ? p.rows : 5;
      p.value =
        p.value !== undefined && p.value !== null ? String(p.value) : '';
    } else if (p.type === 'text') {
      p.size = p.size && p.size > 0 ? p.size : 20;
      p.value =
        p.value !== undefined && p.value !== null ? String(p.value) : '';
    } else if (p.type === 'select') {
      p.items = parseSelectItems(p._itemsText);
      p.value =
        p.value !== undefined && p.value !== null ? String(p.value) : '';
    } else {
      p.value =
        p.value !== undefined && p.value !== null ? String(p.value) : '';
    }
  }

  function buildValidatedParams(): PluginParam[] | null {
    const seenIds = new Set<string>();
    const out: PluginParam[] = [];
    for (const p of plugForm.params) {
      const id = (p.id || '').trim();
      if (!id || !/^\w+$/.test(id)) {
        ElMessage.warning(t('admin.paramIdInvalid'));
        return null;
      }
      if (seenIds.has(id)) {
        ElMessage.warning(t('admin.paramIdDuplicate') + ': ' + id);
        return null;
      }
      seenIds.add(id);

      const title = (p.title || '').trim();
      if (p.type !== 'hidden' && !title) {
        ElMessage.warning(t('admin.paramTitleRequired') + ': ' + id);
        return null;
      }

      const item: PluginParam = {
        id,
        type: p.type,
        title,
        value: '',
      };
      if (p.type === 'text') {
        item.size = Math.min(40, Math.max(1, Number(p.size) || 20));
        item.value =
          p.value !== undefined && p.value !== null ? String(p.value) : '';
      } else if (p.type === 'textarea') {
        item.rows = Math.min(50, Math.max(1, Number(p.rows) || 5));
        item.value =
          p.value !== undefined && p.value !== null ? String(p.value) : '';
      } else if (p.type === 'checkbox') {
        item.value =
          p.value === true ||
          p.value === 1 ||
          p.value === '1' ||
          p.value === 'true'
            ? 1
            : 0;
      } else if (p.type === 'select') {
        const items = parseSelectItems(p._itemsText);
        if (items.length === 0) {
          ElMessage.warning(t('admin.paramSelectItemsRequired') + ': ' + id);
          return null;
        }
        const defVal =
          p.value !== undefined && p.value !== null
            ? String(p.value).trim()
            : '';
        if (defVal && !items.includes(defVal)) {
          ElMessage.warning(
            t('admin.paramSelectDefaultInvalid') + ': ' + defVal,
          );
          return null;
        }
        item.items = items;
        item.value = defVal;
      } else {
        item.value =
          p.value !== undefined && p.value !== null ? String(p.value) : '';
      }
      out.push(item);
    }
    return out;
  }

  function goBack() {
    return router.push({ path: '/admin', query: { tab: 'plugins' } });
  }

  function copyPlugin() {
    if (!editingId.value || plugForm.builtin) return;
    router.push({ path: '/admin/plugins/new', query: { copy: editingId.value } });
  }

  async function savePlugin() {
    if (plugForm.builtin) return;
    const params = buildValidatedParams();
    if (!params) return;

    const payload = {
      title: plugForm.title.trim(),
      enabled: plugForm.enabled,
      command: plugForm.command.trim(),
      builtin: plugForm.builtin,
      cwd: plugForm.cwd.trim(),
      params,
    };

    saving.value = true;
    try {
      if (isEditing.value) {
        await api.updatePlugin(editingId.value, payload);
      } else {
        await api.createPlugin(payload);
      }
      await store.refreshAll();
      ElMessage.success(t('common.success'));
      await goBack();
    } catch (err) {
      if (err instanceof Error) ElMessage.error(err.message);
    } finally {
      saving.value = false;
    }
  }

  async function deletePlugin() {
    if (!editingId.value || plugForm.builtin) return;
    try {
      await ElMessageBox.confirm(
        t('common.delete') + ': ' + (plugForm.title || editingId.value),
        t('common.confirm'),
        {
          type: 'warning',
        },
      );
      deleting.value = true;
      await api.deletePlugin(editingId.value);
      await store.refreshAll();
      ElMessage.success(t('common.success'));
      await goBack();
    } catch (err) {
      if (err !== 'cancel' && err instanceof Error)
        ElMessage.error(err.message);
    } finally {
      deleting.value = false;
    }
  }

  onMounted(initForm);
  watch(
    () => [route.params.id, route.query.copy],
    () => {
      initForm();
    },
  );
  watch(
    () => store.locale,
    () => {
      if (plugForm.builtin) {
        initForm();
      }
    },
  );
</script>
