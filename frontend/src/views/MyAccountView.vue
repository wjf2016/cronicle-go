<template>
  <div>
    <section class="cr-card">
      <div class="cr-section-header">
        <h2 class="cr-section-title">{{ t('account.profileTitle') }}</h2>
      </div>

      <el-form :model="form" label-position="top" @submit.prevent="saveProfile">
        <el-row :gutter="24">
          <el-col :xs="24" :md="12">
            <el-form-item :label="t('common.username')" required>
              <el-input v-model="form.username" autocomplete="username" />
            </el-form-item>

            <el-form-item :label="t('common.fullName')">
              <el-input v-model="form.full_name" />
            </el-form-item>

            <el-form-item :label="t('common.email')">
              <el-input v-model="form.email" type="email" />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :md="12">
            <el-form-item :label="t('account.oldPassword')" required>
              <el-input
                v-model="form.old_password"
                type="password"
                show-password
                autocomplete="current-password"
              />
            </el-form-item>

            <el-form-item :label="t('account.newPassword')">
              <el-input
                v-model="form.new_password"
                type="password"
                show-password
                autocomplete="new-password"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-button type="primary" native-type="submit" :loading="saving">
          {{ t('account.saveProfile') }}
        </el-button>
      </el-form>
    </section>

    <section class="cr-card">
      <ApiKeyManager :title="t('account.myApiKeys')" />
    </section>

    <section class="cr-card">
      <div class="cr-section-header">
        <h3 class="cr-section-title">{{ t('account.deleteTitle') }}</h3>
      </div>
      <p v-if="store.isAdmin" class="cr-muted cr-mb-12">
        {{ t('account.adminCannotDeleteHint') }}
      </p>
      <el-button type="danger" plain :disabled="store.isAdmin" @click="deleteAccount">
        {{ t('account.deleteBtn') }}
      </el-button>
    </section>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';
import ApiKeyManager from '../components/ApiKeyManager.vue';

const router = useRouter();
const store = useAppStore();
const { t } = useI18n();

const saving = ref(false);
const form = reactive({
  username: '',
  full_name: '',
  email: '',
  old_password: '',
  new_password: '',
});

watch(
  () => store.user,
  (u) => {
    if (u) {
      form.username = u.username || '';
      form.full_name = u.full_name || '';
      form.email = u.email || '';
    }
  },
  { immediate: true }
);

async function saveProfile() {
  const username = form.username.trim();
  if (!username) {
    ElMessage.warning(t('login.usernamePlaceholder'));
    return;
  }
  if (!form.old_password) {
    ElMessage.warning(t('account.oldPassword'));
    return;
  }
  saving.value = true;
  try {
    const resp = await api.updateAccount({
      username,
      full_name: form.full_name,
      email: form.email,
      old_password: form.old_password,
      new_password: form.new_password || undefined,
    });
    store.user = resp.user;
    form.username = resp.user.username || '';
    form.old_password = '';
    form.new_password = '';
    ElMessage.success(t('common.success'));
  } catch (err) {
    if (err instanceof Error) ElMessage.error(err.message);
  } finally {
    saving.value = false;
  }
}

async function deleteAccount() {
  try {
    const res = await ElMessageBox.prompt(t('account.deleteConfirm'), t('account.deleteTitle'), {
      inputType: 'password',
      confirmButtonText: t('common.delete'),
      cancelButtonText: t('common.cancel'),
    });
    await api.deleteAccount(res.value || '');
    await store.logout();
    await router.replace('/login');
  } catch (err) {
    if (err !== 'cancel' && err instanceof Error) ElMessage.error(err.message);
  }
}
</script>
