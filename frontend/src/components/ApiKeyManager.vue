<template>
  <div>
    <div class="cr-section-header">
      <h3 class="cr-section-title">{{ title || t('admin.apiKeys') }}</h3>
      <div class="cr-gap-8">
        <a
          :href="apiDocsHref"
          target="_blank"
          rel="noopener noreferrer"
          class="el-button"
        >
          {{ t('admin.apiDocs') }}
        </a>
        <el-button type="primary" @click="openKeyDialog()">{{ t('admin.addApiKey') }}</el-button>
      </div>
    </div>

    <div class="cr-table-wrapper" tabindex="0">
      <el-table :data="visibleKeys" row-key="id" stripe>
        <el-table-column prop="title" :label="t('common.title')" min-width="150" />
        <el-table-column :label="t('admin.apiKeyString')" min-width="250">
          <template #default="{ row }">
            <div class="cr-gap-8">
              <code>{{ isKeyVisible(row.id) ? row.key : maskKey(row.key) }}</code>
              <el-button
                link
                size="small"
                :aria-label="isKeyVisible(row.id) ? t('admin.hideApiKey') : t('admin.showApiKey')"
                :title="isKeyVisible(row.id) ? t('admin.hideApiKey') : t('admin.showApiKey')"
                @click="toggleKeyVisibility(row.id)"
              >
                <el-icon>
                  <Hide v-if="isKeyVisible(row.id)" />
                  <View v-else />
                </el-icon>
              </el-button>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.active ? 'success' : 'info'" size="small">
              {{ row.active ? t('common.enabled') : t('common.disabled') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="240">
          <template #default="{ row }">
            <div class="cr-gap-8">
              <el-button size="small" @click="copyKey(row.key)">
                {{ t('common.copy') }}
              </el-button>
              <el-button size="small" @click="openKeyDialog(row)">{{ t('common.edit') }}</el-button>
              <el-button size="small" type="danger" plain @click="deleteKey(row)">
                {{ t('common.delete') }}
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="keyDialog" :title="keyEditing ? t('common.edit') : t('admin.addApiKey')" width="620px">
      <el-form :model="keyForm" label-width="140px">
        <el-form-item :label="t('common.title')" required>
          <el-input v-model="keyForm.title" />
        </el-form-item>
        <el-form-item :label="t('admin.apiKeyString')" required>
          <div class="cr-gap-8 cr-full-width">
            <el-input v-model="keyForm.key" />
            <el-button @click="generateRandomKey">{{ t('admin.generateKey') }}</el-button>
          </div>
        </el-form-item>
        <el-form-item :label="t('common.description')">
          <el-input v-model="keyForm.description" />
        </el-form-item>
        <el-form-item :label="t('common.enabled')">
          <el-switch v-model="keyForm.active" />
        </el-form-item>
        <el-form-item :label="t('admin.privileges')">
          <div v-if="assignablePrivileges.length > 0">
            <div class="cr-gap-8">
              <el-checkbox
                v-for="priv in assignablePrivileges"
                :key="priv.id"
                :model-value="keyForm.privileges[priv.id] === 1"
                @update:model-value="(v: boolean) => (keyForm.privileges[priv.id] = v ? 1 : 0)"
              >
                {{ priv.title }}
              </el-checkbox>
            </div>
            <div v-if="!store.isAdmin" class="cr-muted">
              {{ t('account.apiKeyPrivilegeLimitHint') }}
            </div>
          </div>
          <span v-else class="cr-muted">
            {{ t('account.noAssignablePrivileges') }}
          </span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="keyDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveKey">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Hide, View } from '@element-plus/icons-vue';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import { copyTextToClipboard } from '../utils/format';
import type { APIKey } from '../types/api';

withDefaults(
  defineProps<{
    title?: string;
  }>(),
  {
    title: '',
  }
);

const router = useRouter();
const store = useAppStore();
const { t, te } = useI18n();

const apiDocsHref = computed(() => router.resolve('/admin/api-docs').href);
const apiKeys = ref<APIKey[]>([]);
const keyDialog = ref(false);
const keyEditing = ref(false);
const keyId = ref('');
const revealedKeys = reactive<Record<string, boolean>>({});

function isKeyVisible(id: string): boolean {
  return Boolean(revealedKeys[id]);
}

function toggleKeyVisibility(id: string) {
  revealedKeys[id] = !revealedKeys[id];
}

function maskKey(keyValue: string): string {
  const len = Math.min(Math.max((keyValue || '').length, 8), 32);
  return '*'.repeat(len);
}

async function copyKey(keyValue: string) {
  const ok = await copyTextToClipboard(keyValue);
  if (ok) {
    ElMessage.success(t('common.copied'));
  } else {
    ElMessage.error(t('common.copyFailed'));
  }
}

const keyForm = reactive<{
  title: string;
  key: string;
  description: string;
  active: boolean;
  privileges: Record<string, number>;
}>({
  title: '',
  key: '',
  description: '',
  active: true,
  privileges: {},
});

const assignablePrivileges = computed(() => {
  const raw = (store.config && store.config.privilege_list) || [
    { id: 'create_events', title: 'Create Events' },
    { id: 'edit_events', title: 'Edit Events' },
    { id: 'delete_events', title: 'Delete Events' },
    { id: 'run_events', title: 'Run Events' },
    { id: 'abort_events', title: 'Abort Events' },
    { id: 'state_update', title: 'Toggle Scheduler' },
  ];
  return raw
    .filter((priv) => priv.id !== 'admin')
    .filter((priv) => store.isAdmin || store.hasPrivilege(priv.id))
    .map((priv) => {
      const key = 'admin.privilegeItems.' + priv.id;
      return {
        id: priv.id,
        title: te(key) ? t(key) : priv.title,
      };
    });
});

const visibleKeys = computed(() => {
  if (!store.user) {
    return [];
  }
  const uname = store.user.username;
  return apiKeys.value.filter((item) => item.username === uname);
});

async function loadKeys() {
  const resp = await api.listAPIKeys();
  apiKeys.value = resp.rows;
}

function generateRandomKey() {
  const bytes = new Uint8Array(16);
  window.crypto.getRandomValues(bytes);
  keyForm.key = Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

function openKeyDialog(k?: APIKey) {
  keyEditing.value = Boolean(k);
  keyId.value = k ? k.id : '';
  keyForm.title = k ? k.title : '';
  keyForm.key = k ? k.key : '';
  if (!k) generateRandomKey();
  keyForm.description = k ? k.description : '';
  keyForm.active = k ? k.active : true;

  const allowedIds = new Set(assignablePrivileges.value.map((p) => p.id));
  const nextPrivs: Record<string, number> = {};
  if (k && k.privileges) {
    for (const [privId, val] of Object.entries(k.privileges)) {
      if (val === 1 && allowedIds.has(privId)) {
        nextPrivs[privId] = 1;
      }
    }
  } else {
    for (const priv of assignablePrivileges.value) {
      nextPrivs[priv.id] = 1;
    }
  }
  keyForm.privileges = nextPrivs;
  keyDialog.value = true;
}

async function saveKey() {
  const allowedIds = new Set(assignablePrivileges.value.map((p) => p.id));
  const privileges: Record<string, number> = {};
  for (const [privId, val] of Object.entries(keyForm.privileges)) {
    if (val === 1 && allowedIds.has(privId)) {
      privileges[privId] = 1;
    }
  }
  const payload = Object.assign({}, keyForm, { privileges });
  try {
    if (keyEditing.value) {
      await api.updateAPIKey(keyId.value, payload);
    } else {
      await api.createAPIKey(payload);
    }
    await loadKeys();
    keyDialog.value = false;
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  }
}

async function deleteKey(k: APIKey) {
  try {
    await ElMessageBox.confirm(t('common.delete') + ': ' + k.title, t('common.confirm'), {
      type: 'warning',
    });
    await api.deleteAPIKey(k.id);
    await loadKeys();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

onMounted(() => {
  loadKeys();
});
</script>
