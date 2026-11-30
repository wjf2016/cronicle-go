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
          <el-table :data="store.categories" row-key="id" stripe>
            <el-table-column :label="t('common.title')" min-width="160">
              <template #default="{ row }">
                {{ formatCategoryTitle(row.id, row.title, t) }}
              </template>
            </el-table-column>
            <el-table-column prop="id" label="ID" width="130" />
            <el-table-column prop="max_children" :label="t('schedule.maxChildren')" min-width="230" />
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
          <el-button type="primary" @click="goCreatePlugin">{{ t('admin.addPlugin') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="store.plugins" row-key="id" stripe>
            <el-table-column :label="t('common.title')" min-width="170">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <router-link :to="'/admin/plugins/' + encodeURIComponent(row.id) + '/edit'">
                    {{ formatPluginTitle(row.id, row.title, t) }}
                  </router-link>
                  <el-tag v-if="row.builtin" size="small">{{ t('admin.builtinTag') }}</el-tag>
                </div>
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
            <el-table-column :label="t('common.actions')" width="230">
              <template #default="{ row }">
                <div class="cr-gap-8">
                  <el-button size="small" @click="goEditPlugin(row.id)">
                    {{ row.builtin ? t('common.view') : t('common.edit') }}
                  </el-button>
                  <el-button v-if="!row.builtin" size="small" @click="goCopyPlugin(row.id)">
                    {{ t('common.copy') }}
                  </el-button>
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
          <el-table :data="users" row-key="username" stripe>
            <el-table-column prop="username" :label="t('common.username')" width="140" />
            <el-table-column prop="full_name" :label="t('common.fullName')" width="160" />
            <el-table-column prop="email" :label="t('common.email')" min-width="200" />
            <el-table-column :label="t('admin.role')" width="110">
              <template #default="{ row }">
                <el-tag
                  :type="row.privileges && row.privileges.admin === 1 ? 'warning' : 'info'"
                  size="small"
                >
                  {{ row.privileges && row.privileges.admin === 1 ? t('admin.roleAdmin') : t('admin.roleUser') }}
                </el-tag>
              </template>
            </el-table-column>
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
                    v-if="store.user && row.username !== store.user.username && !(row.privileges && row.privileges.admin === 1)"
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

      <!-- 活动日志 -->
      <el-tab-pane :label="t('admin.activity')" name="activity">
        <div class="cr-section-header">
          <h3 class="cr-section-title">{{ t('admin.activity') }}</h3>
          <el-button @click="loadActivities">{{ t('common.refresh') }}</el-button>
        </div>
        <div class="cr-table-wrapper" tabindex="0">
          <el-table :data="activities" row-key="id" stripe>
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

    <!-- 用户弹窗 -->
    <el-dialog v-model="userDialog" :title="userEditing ? t('common.edit') : t('admin.addUser')" width="620px">
      <el-form :model="userForm" label-width="140px">
        <el-form-item :label="t('common.username')" required>
          <el-input v-model="userForm.username" />
        </el-form-item>
        <el-form-item :label="t('common.fullName')" required><el-input v-model="userForm.full_name" /></el-form-item>
        <el-form-item :label="t('common.email')" required><el-input v-model="userForm.email" /></el-form-item>
        <el-form-item :label="t('common.password')" :required="!userEditing">
          <el-input v-model="userForm.password" type="password" show-password />
        </el-form-item>
        <el-form-item :label="t('common.enabled')">
          <el-switch v-model="userForm.active" :disabled="userIsAdmin" />
        </el-form-item>
        <el-form-item :label="t('admin.role')">
          <div>
            <el-tag :type="userIsAdmin ? 'warning' : 'info'" size="small">
              {{ userIsAdmin ? t('admin.roleAdmin') : t('admin.roleUser') }}
            </el-tag>
            <div class="cr-muted">
              {{ userIsAdmin ? t('admin.roleAdminHint') : t('admin.roleUserHint') }}
            </div>
          </div>
        </el-form-item>
        <el-form-item v-if="!userIsAdmin" :label="t('admin.privileges')">
          <div class="cr-gap-8">
            <el-checkbox
              v-for="priv in regularPrivilegeList"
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
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import {
  DEFAULT_CATEGORY_DESC,
  DEFAULT_CATEGORY_ID,
  DEFAULT_CATEGORY_TITLE,
  formatCategoryDescription,
  formatCategoryTitle,
  formatDateTime,
  formatPluginTitle,
} from '../utils/format';
import type { Activity, Category, Plugin, User } from '../types/api';

const route = useRoute();
const router = useRouter();
const store = useAppStore();
const { t, te } = useI18n();

const validTabs = ['categories', 'plugins', 'users', 'activity'];
const activeTab = ref('categories');
const users = ref<User[]>([]);
const activities = ref<Activity[]>([]);
const actPage = ref(1);
const actTotal = ref(0);

const privilegeList = computed(() => {
  const raw = (store.config && store.config.privilege_list) || [
    { id: 'admin', title: 'Administrator' },
    { id: 'create_events', title: 'Create Events' },
    { id: 'edit_events', title: 'Edit Events' },
    { id: 'delete_events', title: 'Delete Events' },
    { id: 'run_events', title: 'Run Events' },
    { id: 'abort_events', title: 'Abort Events' },
    { id: 'state_update', title: 'Toggle Scheduler' },
  ];
  return raw.map((priv) => {
    const key = 'admin.privilegeItems.' + priv.id;
    return {
      id: priv.id,
      title: te(key) ? t(key) : priv.title,
    };
  });
});

const regularPrivilegeList = computed(() =>
  privilegeList.value.filter((priv) => priv.id !== 'admin')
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
  catForm.title = cat ? formatCategoryTitle(cat.id, cat.title, t) : '';
  catForm.enabled = cat ? cat.enabled : true;
  catForm.description = cat ? formatCategoryDescription(cat.id, cat.description, t) : '';
  catForm.max_children = cat ? cat.max_children : 0;
  catForm.notify_success = cat ? cat.notify_success : '';
  catForm.notify_fail = cat ? cat.notify_fail : '';
  catForm.web_hook = cat ? cat.web_hook : '';
  catDialog.value = true;
}

async function saveCat() {
  try {
    const payload = { ...catForm };
    if (catEditing.value && catId.value === DEFAULT_CATEGORY_ID) {
      if (payload.title.trim() === t('admin.defaultCategoryTitle')) {
        payload.title = DEFAULT_CATEGORY_TITLE;
      }
      if (payload.description.trim() === t('admin.defaultCategoryDesc')) {
        payload.description = DEFAULT_CATEGORY_DESC;
      }
    }
    if (catEditing.value) {
      await api.updateCategory(catId.value, payload);
    } else {
      await api.createCategory(payload);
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
    await ElMessageBox.confirm(
      t('common.delete') + ': ' + formatCategoryTitle(cat.id, cat.title, t),
      t('common.confirm'),
      {
        type: 'warning',
      }
    );
    await api.deleteCategory(cat.id);
    await store.refreshAll();
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}

// Plugins
function goCreatePlugin() {
  router.push('/admin/plugins/new');
}

function goEditPlugin(pluginId: string) {
  router.push('/admin/plugins/' + encodeURIComponent(pluginId) + '/edit');
}

function goCopyPlugin(pluginId: string) {
  router.push({ path: '/admin/plugins/new', query: { copy: pluginId } });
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
const userOriginalUsername = ref('');
const userIsAdmin = ref(false);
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
  userOriginalUsername.value = u ? u.username : '';
  userIsAdmin.value = Boolean(u && u.privileges && u.privileges.admin === 1);
  userForm.username = u ? u.username : '';
  userForm.full_name = u ? u.full_name : '';
  userForm.email = u ? u.email : '';
  userForm.password = '';
  userForm.active = u ? u.active : true;
  const nextPrivs = u ? Object.assign({}, u.privileges) : { create_events: 1, edit_events: 1 };
  nextPrivs.admin = userIsAdmin.value ? 1 : 0;
  userForm.privileges = nextPrivs;
  userDialog.value = true;
}

async function saveUser() {
  const trimmedUsername = userForm.username.trim();
  if (!trimmedUsername) {
    ElMessage.warning(t('login.usernamePlaceholder'));
    return;
  }
  const privileges = Object.assign({}, userForm.privileges, { admin: userIsAdmin.value ? 1 : 0 });
  try {
    if (userEditing.value) {
      const resp = await api.updateUser(userOriginalUsername.value, {
        username: trimmedUsername,
        full_name: userForm.full_name,
        email: userForm.email,
        active: userIsAdmin.value ? true : userForm.active,
        privileges,
        password: userForm.password || undefined,
      });
      if (store.user && store.user.username === userOriginalUsername.value) {
        store.user = resp.user;
      }
    } else {
      await api.createUser({
        username: trimmedUsername,
        full_name: userForm.full_name,
        email: userForm.email,
        password: userForm.password,
        active: userForm.active,
        privileges,
      });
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

// Activity
async function loadActivities() {
  const offset = (actPage.value - 1) * 50;
  const resp = await api.listActivity(offset, 50);
  activities.value = resp.rows;
  actTotal.value = resp.total;
}

function onTabChange(tabName: string | number) {
  if (tabName === 'users' && users.value.length === 0) loadUsers();
  if (tabName === 'activity' && activities.value.length === 0) loadActivities();
}

function syncTabFromQuery() {
  const qTab = typeof route.query.tab === 'string' ? route.query.tab : '';
  if (qTab && validTabs.includes(qTab)) {
    activeTab.value = qTab;
    onTabChange(qTab);
  }
}

onMounted(() => {
  syncTabFromQuery();
  loadUsers();
});

watch(
  () => route.query.tab,
  () => {
    syncTabFromQuery();
  }
);
</script>
