<template>
  <el-config-provider :locale="elementLocale">
    <div v-if="isLoginRoute" class="cr-shell">
      <router-view />
    </div>
    <div v-else class="cr-shell">
      <header class="cr-header">
        <div class="cr-header-inner">
          <div class="cr-gap-8">
            <router-link to="/" class="cr-brand">
              <el-icon><Timer /></el-icon>
              <span>Cronicle Go</span>
            </router-link>

            <nav class="cr-nav" aria-label="Main navigation">
              <router-link to="/" class="cr-nav-link">{{
                t('nav.home')
              }}</router-link>
              <router-link to="/schedule" class="cr-nav-link">{{
                t('nav.schedule')
              }}</router-link>
              <router-link to="/history" class="cr-nav-link">{{
                t('nav.completed')
              }}</router-link>
              <router-link to="/account" class="cr-nav-link">{{
                t('nav.myAccount')
              }}</router-link>
              <router-link
                v-if="store.isAdmin"
                to="/admin"
                class="cr-nav-link"
                >{{ t('nav.admin') }}</router-link
              >
            </nav>
          </div>

          <div class="cr-header-actions">
            <el-tooltip
              :content="
                store.wsConnected
                  ? t('common.wsConnected')
                  : t('common.wsDisconnected')
              ">
              <el-tag
                :type="store.wsConnected ? 'success' : 'danger'"
                size="small"
                effect="plain">
                {{ store.hostname || 'localhost' }}
              </el-tag>
            </el-tooltip>

            <el-button
              v-if="store.hasPrivilege('state_update')"
              :type="store.state.enabled ? 'success' : 'warning'"
              size="small"
              plain
              @click="handleToggleScheduler">
              {{
                store.state.enabled
                  ? t('nav.schedulerOn')
                  : t('nav.schedulerOff')
              }}
            </el-button>
            <el-tag
              v-else
              :type="store.state.enabled ? 'success' : 'warning'"
              size="small">
              {{
                store.state.enabled
                  ? t('nav.schedulerOn')
                  : t('nav.schedulerOff')
              }}
            </el-tag>

            <el-dropdown @command="handleLocaleChange">
              <el-button size="small" text class="cr-header-text-btn">
                {{ store.locale === 'zh-CN' ? '中文' : 'English' }}
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="zh-CN">中文</el-dropdown-item>
                  <el-dropdown-item command="en">English</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>

            <el-dropdown @command="handleThemeChange">
              <el-button size="small" text class="cr-header-text-btn">
                {{ t('common.theme') }}
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="auto">{{
                    t('common.themeAuto')
                  }}</el-dropdown-item>
                  <el-dropdown-item command="light">{{
                    t('common.themeLight')
                  }}</el-dropdown-item>
                  <el-dropdown-item command="dark">{{
                    t('common.themeDark')
                  }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>

            <el-dropdown @command="handleUserCommand">
              <el-button size="small" type="primary" plain>
                {{
                  store.user ? store.user.full_name || store.user.username : ''
                }}
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="account">{{
                    t('nav.myAccount')
                  }}</el-dropdown-item>
                  <el-dropdown-item command="logout" divided>{{
                    t('nav.logout')
                  }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </header>

      <main class="cr-main">
        <router-view />
      </main>

      <footer class="cr-footer">
        <span>Cronicle Go · Standalone Scheduler</span>
        <span>{{ store.version }}</span>
      </footer>
    </div>
  </el-config-provider>
</template>

<script setup lang="ts">
  import { computed } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useI18n } from 'vue-i18n';
  import { ElMessage, ElMessageBox } from 'element-plus';
  import zhCn from 'element-plus/es/locale/lang/zh-cn';
  import en from 'element-plus/es/locale/lang/en';
  import { useAppStore } from './stores/app';
  import { api } from './api/client';

  const route = useRoute();
  const router = useRouter();
  const store = useAppStore();
  const { t, locale } = useI18n();

  const isLoginRoute = computed(() => route.name === 'Login');
  const elementLocale = computed(() => (store.locale === 'zh-CN' ? zhCn : en));

  function handleLocaleChange(val: 'zh-CN' | 'en') {
    store.setLocale(val);
    locale.value = val;
    document.documentElement.lang = val;
  }

  function handleThemeChange(val: 'light' | 'dark' | 'auto') {
    store.setTheme(val);
  }

  async function handleToggleScheduler() {
    const next = !store.state.enabled;
    const actionText = next ? t('nav.enable') : t('nav.disable');
    try {
      await ElMessageBox.confirm(
        t('nav.toggleSchedulerConfirm', { action: actionText }),
        t('common.confirm'),
        { type: 'warning' },
      );
      const resp = await api.updateSchedulerState(next);
      store.state = resp.state;
      ElMessage.success(next ? t('nav.schedulerOn') : t('nav.schedulerOff'));
    } catch (err) {
      if (err !== 'cancel' && err instanceof Error) {
        ElMessage.error(err.message);
      }
    }
  }

  async function handleUserCommand(cmd: string) {
    if (cmd === 'account') {
      await router.push('/account');
    } else if (cmd === 'logout') {
      await store.logout();
      await router.push('/login');
    }
  }
</script>
