<template>
  <div class="cr-card">
    <el-tabs v-model="activeTab" @tab-change="onTabChange">
      <!-- 分类管理 -->
      <el-tab-pane :label="t('admin.categories')" name="categories">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.categories') }}</h3>
          <el-button type="primary" @click="openCatDialog()">{{ t('admin.addCategory') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="store.categories" stripe>
            <el-table-column prop="title" :label="t('common.title')" min-width="160" />
            <el-table-column prop="id" label="ID" width="130" />
            <el-table-column prop="max_children" :label="t('schedule.maxChildren')" width="150" />
            <el-table-column :label="t('common.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'info'" size="small">
                  {{ row.enabled ? t('common.enabled') : t('common.disabled') }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('common.actions')" width="180">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <el-button size="small" @click="openCatDialog(row)">{{ t('common.edit') }}</el-button>
                  <el-button size="small" type="danger" plain @click="deleteCat(row)">
                    {{ t('common.delete') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 插件管理 -->
      <el-tab-pane :label="t('admin.plugins')" name="plugins">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.plugins') }}</h3>
          <el-button type="primary" @click="openPlugDialog()">{{ t('admin.addPlugin') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="store.plugins" stripe>
            <el-table-column :label="t('common.title')" min-width="170">
              <template #default="{ row }">
                <span>{{ row.title }}</span>
                <el-tag v-if="row.builtin" size="small" class="cr-mt-12">{{ t('admin.builtinTag') }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="id" label="ID" width="130" />
            <el-table-column prop="command" :label="t('admin.command')" min-width="220" />
            <el-table-column :label="t('common.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'info'" size="small">
                  {{ row.enabled ? t('common.enabled') : t('common.disabled') }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('common.actions')" width="180">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <el-button size="small" @click="openPlugDialog(row)">{{ t('common.edit') }}</el-button>
                  <el-button v-if="!row.builtin" size="small" type="danger" plain @click="deletePlug(row)">
                    {{ t('common.delete') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 用户管理 -->
      <el-tab-pane :label="t('admin.users')" name="users">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.users') }}</h3>
          <el-button type="primary" @click="openUserDialog()">{{ t('admin.addUser') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="users" stripe>
            <el-table-column prop="username" :label="t('common.username')" width="140" />
            <el-table-column prop="full_name" :label="t('common.fullName')" width="160" />
            <el-table-column prop="email" :label="t('common.email')" min-width="200" />
            <el-table-column :label="t('common.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.active ? 'success' : 'danger'" size="small">
                  {{ row.active ? t('common.enabled') : t('common.disabled') }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('common.actions')" width="180">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <el-button size="small" @click="openUserDialog(row)">{{ t('common.edit') }}</el-button>
                  <el-button
                    v-if="store.user && row.username !== store.user.username"
                    size="small"
                    type="danger"
                    plain
                    @click="deleteUser(row)"
                  >
                    {{ t('common.delete') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- API 密钥 -->
      <el-tab-pane :label="t('admin.apiKeys')" name="apiKeys">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.apiKeys') }}</h3>
          <el-button type="primary" @click="openKeyDialog()">{{ t('admin.addApiKey') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="apiKeys" stripe>
            <el-table-column prop="title" :label="t('common.title')" min-width="160" />
            <el-table-column prop="key" :label="t('admin.apiKeyString')" min-width="220" />
            <el-table-column :label="t('common.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.active ? 'success' : 'info'" size="small">
                  {{ row.active ? t('common.enabled') : t('common.disabled') }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="t('common.actions')" width="180">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <el-button size="small" @click="openKeyDialog(row)">{{ t('common.edit') }}</el-button>
                  <el-button size="small" type="danger" plain @click="deleteKey(row)">
                    {{ t('common.delete') }}
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 活动日志 -->
      <el-tab-pane :label="t('admin.activity')" name="activity">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.activity') }}</h3>
          <el-button @click="loadActivities">{{ t('common.refresh') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="activities" stripe>
            <el-table-column :label="t('history.startTime')" width="180">
              <template #default="{ row }">{{ formatDateTime(row.epoch, store.locale) }}</template>
            </el-table-column>
            <el-table-column prop="action" :label="t('admin.actionType')" width="140" />
            <el-table-column :label="t('admin.operator')" width="140">
              <template #default="{ row }">{{ row.username || row.api_title || '--' }}</template>
            </el-table-column>
            <el-table-column prop="ip" :label="t('admin.ipAddress')" width="130" />
            <el-table-column prop="description" :label="t('common.description')" min-width="260" />
          </el-table>
        </div>
        <div class="cr-pagination-wrap">
          <el-pagination
            v-model:current-page="actPage"
            :page-size="50"
            :total="actTotal"
            layout="total, prev, pager, next"
            @current-change="loadActivities"
          />
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 分类弹窗 -->
    <el-dialog v-model="catDialog" :title="catEditing ? t('common.edit') : t('admin.addCategory')" width="620px">
      <el-form :model="catForm" label-width="150px">
        <el-form-item :label="t('common.title')" required><el-input v-model="catForm.title" /></el-form-item>
        <el-form-item :label="t('common.enabled')"><el-switch v-model="catForm.enabled" /></el-form-item>
        <el-form-item :label="t('common.description')"><el-input v-model="catForm.description" /></el-form-item>
        <el-form-item :label="t('schedule.maxChildren')"><el-input-number v-model="catForm.max_children" :min="0" /></el-form-item>
        <el-form-item :label="t('schedule.notifySuccess')"><el-input v-model="catForm.notify_success" /></el-form-item>
        <el-form-item :label="t('schedule.notifyFail')"><el-input v-model="catForm.notify_fail" /></el-form-item>
        <el-form-item :label="t('schedule.webHook')"><el-input v-model="catForm.web_hook" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="catDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveCat">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- 插件弹窗 -->
    <el-dialog v-model="plugDialog" :title="plugEditing ? t('common.edit') : t('admin.addPlugin')" width="700px">
      <el-form :model="plugForm" label-width="140px">
        <el-form-item :label="t('common.title')" required><el-input v-model="plugForm.title" /></el-form-item>
        <el-form-item :label="t('common.enabled')"><el-switch v-model="plugForm.enabled" /></el-form-item>
        <el-form-item :label="t('admin.command')" required>
          <el-input v-model="plugForm.command" :disabled="plugForm.builtin" />
        </el-form-item>
        <el-form-item :label="t('admin.cwd')"><el-input v-model="plugForm.cwd" /></el-form-item>
        <el-form-item :label="t('admin.paramsDef')">
          <div class="cr-full-width">
            <div v-for="(p, idx) in plugForm.params" :key="idx" class="cr-gap-8 cr-mb-12">
              <el-input v-model="p.id" placeholder="id" class="cr-w-140" />
              <el-select v-model="p.type" class="cr-w-140">
                <el-option label="text" value="text" />
                <el-option label="textarea" value="textarea" />
                <el-option label="checkbox" value="checkbox" />
                <el-option label="select" value="select" />
                <el-option label="hidden" value="hidden" />
              </el-select>
              <el-input v-model="p.title" placeholder="title" class="cr-w-180" />
              <el-button type="danger" plain size="small" @click="plugForm.params.splice(idx, 1)">
                {{ t('common.delete') }}
              </el-button>
            </div>
            <el-button size="small" @click="addPlugParam">{{ t('admin.addParam') }}</el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="plugDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="savePlug">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- 用户弹窗 -->
    <el-dialog v-model="userDialog" :title="userEditing ? t('common.edit') : t('admin.addUser')" width="620px">
      <el-form :model="userForm" label-width="140px">
        <el-form-item :label="t('common.username')" required>
          <el-input v-model="userForm.username" :disabled="userEditing" />
        </el-form-item>
        <el-form-item :label="t('common.fullName')" required><el-input v-model="userForm.full_name" /></el-form-item>
        <el-form-item :label="t('common.email')" required><el-input v-model="userForm.email" /></el-form-item>
        <el-form-item :label="t('common.password')" :required="!userEditing">
          <el-input v-model="userForm.password" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('common.enabled')"><el-switch v-model="userForm.active" /></el-form-item>
        <el-form-item :label="t('admin.privileges')">
          <div class="cr-gap-8">
            <el-checkbox
              v-for="priv in privilegeList"
              :key="priv.id"
              :model-value="userForm.privileges[priv.id] === 1"
              @update:model-value="(v: boolean) => (userForm.privileges[priv.id] = v ? 1 : 0)"
            >
              {{ priv.title }}
            </el-checkbox>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="userDialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveUser">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- API Key 弹窗 -->
    <el-dialog v-model="keyDialog" :title="keyEditing ? t('common.edit') : t('admin.addApiKey')" width="620px">
      <el-form :model="keyForm" label-width="140px">
        <el-form-item :label="t('common.title')" required><el-input v-model="keyForm.title" /></el-form-item>
        <el-form-item :label="t('admin.apiKeyString')" required>
          <div class="cr-gap-8 cr-full-width">
            <el-input v-model="keyForm.key" />
            <el-button @click="generateRandomKey">{{ t('admin.generateKey') }}</el-button>
          </div>
        </el-form-item>
        <el-form-item :label="t('common.description')"><el-input v-model="keyForm.description" /></el-form-item>
        <el-form-item :label="t('common.enabled')"><el-switch v-model="keyForm.active" /></el-form-item>
        <el-form-item :label="t('admin.privileges')">
          <div class="cr-gap-8">
            <el-checkbox
              v-for="priv in privilegeList"
              :key="priv.id"
              :model-value="keyForm.privileges[priv.id] === 1"
              @update:model-value="(v: boolean) => (keyForm.privileges[priv.id] = v ? 1 : 0)"
            >
              {{ priv.title }}
            </el-checkbox>
          </div>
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
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import { formatDateTime } from '../utils/format';
import type { Activity, APIKey, Category, Plugin, PluginParam, User } from '../types/api';

const store = useAppStore();
const { t } = useI18n();

const activeTab = ref('categories');
const users = ref<User[]>([]);
const apiKeys = ref<APIKey[]>([]);
const activities = ref<Activity[]>([]);
const actPage = ref(1);
const actTotal = ref(0);

const privilegeList = computed(
  () =>
    (store.config && store.config.privilege_list) || [
      { id: 'admin', title: 'Administrator' },
      { id: 'create_events', title: 'Create Events' },
      { id: 'edit_events', title: 'Edit Events' },
      { id: 'delete_events', title: 'Delete Events' },
      { id: 'run_events', title: 'Run Events' },
      { id: 'abort_events', title: 'Abort Events' },
      { id: 'state_update', title: 'Toggle Scheduler' },
    ]
);

// Categories
const catDialog = ref(false);
const catEditing = ref(false);
const catId = ref('');
const catForm = reactive({
  title: '',
  enabled: true,
  description: '',
  max_children: 0,
  notify_success: '',
  notify_fail: '',
  web_hook: '',
});

function openCatDialog(cat?: Category) {
  catEditing.value = Boolean(cat);
  catId.value = cat ? cat.id : '';
  catForm.title = cat ? cat.title : '';
  catForm.enabled = cat ? cat.enabled : true;
  catForm.description = cat ? cat.description : '';
  catForm.max_children = cat ? cat.max_children : 0;
  catForm.notify_success = cat ? cat.notify_success : '';
  catForm.notify_fail = cat ? cat.notify_fail : '';
  catForm.web_hook = cat ? cat.web_hook : '';
  catDialog.value = true;
}

async function saveCat() {
  try {
    if (catEditing.value) {
      await api.updateCategory(catId.value, catForm);
    } else {
      await api.createCategory(catForm);
    }
    await store.refreshAll();
    catDialog.value = false;
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  }
}

async function deleteCat(cat: Category) {
  try {
    await ElMessageBox.confirm(t('common.delete') + ': ' + cat.title, t('common.confirm'), {
      type: 'warning',
    });
    await api.deleteCategory(cat.id);
    await store.refreshAll();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// Plugins
const plugDialog = ref(false);
const plugEditing = ref(false);
const plugId = ref('');
const plugForm = reactive<{
  title: string;
  enabled: boolean;
  command: string;
  builtin: boolean;
  cwd: string;
  params: PluginParam[];
}>({
  title: '',
  enabled: true,
  command: '',
  builtin: false,
  cwd: '',
  params: [],
});

function openPlugDialog(plug?: Plugin) {
  plugEditing.value = Boolean(plug);
  plugId.value = plug ? plug.id : '';
  plugForm.title = plug ? plug.title : '';
  plugForm.enabled = plug ? plug.enabled : true;
  plugForm.command = plug ? plug.command : '';
  plugForm.builtin = plug ? plug.builtin : false;
  plugForm.cwd = plug ? plug.cwd || '' : '';
  plugForm.params = plug ? JSON.parse(JSON.stringify(plug.params || [])) : [];
  plugDialog.value = true;
}

function addPlugParam() {
  plugForm.params.push({ id: '', type: 'text', title: '', value: '' });
}

async function savePlug() {
  try {
    if (plugEditing.value) {
      await api.updatePlugin(plugId.value, plugForm);
    } else {
      await api.createPlugin(plugForm);
    }
    await store.refreshAll();
    plugDialog.value = false;
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  }
}

async function deletePlug(plug: Plugin) {
  try {
    await ElMessageBox.confirm(t('common.delete') + ': ' + plug.title, t('common.confirm'), {
      type: 'warning',
    });
    await api.deletePlugin(plug.id);
    await store.refreshAll();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// Users
const userDialog = ref(false);
const userEditing = ref(false);
const userForm = reactive<{
  username: string;
  full_name: string;
  email: string;
  password: string;
  active: boolean;
  privileges: Record<string, number>;
}>({
  username: '',
  full_name: '',
  email: '',
  password: '',
  active: true,
  privileges: {},
});

async function loadUsers() {
  const resp = await api.listUsers();
  users.value = resp.rows;
}

function openUserDialog(u?: User) {
  userEditing.value = Boolean(u);
  userForm.username = u ? u.username : '';
  userForm.full_name = u ? u.full_name : '';
  userForm.email = u ? u.email : '';
  userForm.password = '';
  userForm.active = u ? u.active : true;
  userForm.privileges = u ? Object.assign({}, u.privileges) : { create_events: 1, edit_events: 1 };
  userDialog.value = true;
}

async function saveUser() {
  try {
    if (userEditing.value) {
      await api.updateUser(userForm.username, {
        full_name: userForm.full_name,
        email: userForm.email,
        active: userForm.active,
        privileges: userForm.privileges,
        password: userForm.password || undefined,
      });
    } else {
      await api.createUser(userForm);
    }
    await loadUsers();
    userDialog.value = false;
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  }
}

async function deleteUser(u: User) {
  try {
    await ElMessageBox.confirm(t('common.delete') + ': ' + u.username, t('common.confirm'), {
      type: 'warning',
    });
    await api.deleteUser(u.username);
    await loadUsers();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// API Keys
const keyDialog = ref(false);
const keyEditing = ref(false);
const keyId = ref('');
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

async function loadAPIKeys() {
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
  keyForm.privileges = k ? Object.assign({}, k.privileges) : { run_events: 1 };
  keyDialog.value = true;
}

async function saveKey() {
  try {
    if (keyEditing.value) {
      await api.updateAPIKey(keyId.value, keyForm);
    } else {
      await api.createAPIKey(keyForm);
    }
    await loadAPIKeys();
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
    await loadAPIKeys();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// Activity
async function loadActivities() {
  const offset = (actPage.value - 1) * 50;
  const resp = await api.listActivity(offset, 50);
  activities.value = resp.rows;
  actTotal.value = resp.total;
}

function onTabChange(tabName: string | number) {
  if (tabName === 'users' && users.value.length === 0) loadUsers();
  if (tabName === 'apiKeys' && apiKeys.value.length === 0) loadAPIKeys();
  if (tabName === 'activity' && activities.value.length === 0) loadActivities();
}

onMounted(() => {
  loadUsers();
});
</script>
