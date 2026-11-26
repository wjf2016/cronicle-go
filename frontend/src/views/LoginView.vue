<template>
  <div class="cr-login-wrap">
    <el-card class="cr-login-card">
      <template #header>
        <div class="cr-section-header">
          <div>
            <h2 class="cr-section-title">{{ isRegister ? t('login.registerBtn') : t('login.title') }}</h2>
            <p class="cr-muted">{{ t('login.subtitle') }}</p>
          </div>
          <el-button size="small" text @click="toggleLocale">
            {{ store.locale === 'zh-CN' ? 'EN' : '中文' }}
          </el-button>
        </div>
      </template>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent="handleSubmit"
      >
        <el-form-item :label="t('common.username')" prop="username">
          <el-input
            v-model="form.username"
            :placeholder="t('login.usernamePlaceholder')"
            autocomplete="username"
          />
        </el-form-item>

        <el-form-item :label="t('common.password')" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            :placeholder="t('login.passwordPlaceholder')"
            :autocomplete="isRegister ? 'new-password' : 'current-password'"
          />
        </el-form-item>

        <template v-if="isRegister">
          <el-form-item :label="t('common.fullName')" prop="full_name">
            <el-input v-model="form.full_name" :placeholder="t('login.fullNamePlaceholder')" />
          </el-form-item>
          <el-form-item :label="t('common.email')" prop="email">
            <el-input
              v-model="form.email"
              type="email"
              autocomplete="email"
              :placeholder="t('login.emailPlaceholder')"
            />
          </el-form-item>
        </template>

        <el-button
          type="primary"
          native-type="submit"
          class="cr-full-width cr-mt-12"
          :loading="submitting"
        >
          {{ isRegister ? t('login.registerBtn') : t('login.loginBtn') }}
        </el-button>
      </el-form>

      <div v-if="allowRegister" class="cr-mt-16">
        <el-button text type="primary" class="cr-full-width" @click="isRegister = !isRegister">
          {{ isRegister ? t('login.backToLogin') : t('login.noAccount') }}
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';
import { useAppStore } from '../stores/app';
import { api } from '../api/client';

const route = useRoute();
const router = useRouter();
const store = useAppStore();
const { t, locale } = useI18n();

const formRef = ref<FormInstance>();
const isRegister = ref(false);
const submitting = ref(false);

const form = reactive({
  username: '',
  password: '',
  full_name: '',
  email: '',
});

const allowRegister = computed(() => Boolean(store.config && store.config.free_accounts));

const rules = computed<FormRules>(() => ({
  username: [{ required: true, message: t('login.usernamePlaceholder'), trigger: 'blur' }],
  password: [{ required: true, message: t('login.passwordPlaceholder'), trigger: 'blur' }],
  email: isRegister.value
    ? [{ required: true, type: 'email', message: t('login.emailPlaceholder'), trigger: 'blur' }]
    : [],
}));

function toggleLocale() {
  const next = store.locale === 'zh-CN' ? 'en' : 'zh-CN';
  store.setLocale(next);
  locale.value = next;
}

async function handleSubmit() {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    if (isRegister.value) {
      await api.register({
        username: form.username,
        password: form.password,
        full_name: form.full_name || form.username,
        email: form.email,
      });
      ElMessage.success(t('login.registerSuccess'));
      isRegister.value = false;
    } else {
      await store.login(form.username, form.password);
      ElMessage.success(t('login.loginSuccess'));
      const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/';
      await router.replace(redirect);
    }
  } catch (err) {
    if (err instanceof Error) {
      ElMessage.error(err.message);
    }
  } finally {
    submitting.value = false;
  }
}
</script>
