import { createRouter, createWebHashHistory } from 'vue-router';
import { useAppStore } from '../stores/app';

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('../views/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      name: 'Home',
      component: () => import('../views/HomeView.vue'),
    },
    {
      path: '/schedule',
      name: 'Schedule',
      component: () => import('../views/ScheduleView.vue'),
    },
    {
      path: '/schedule/new',
      name: 'EventCreate',
      component: () => import('../views/EventFormView.vue'),
    },
    {
      path: '/schedule/:id/edit',
      name: 'EventEdit',
      component: () => import('../views/EventFormView.vue'),
    },
    {
      path: '/history',
      name: 'History',
      component: () => import('../views/HistoryView.vue'),
    },
    {
      path: '/jobs/:id',
      name: 'JobDetails',
      component: () => import('../views/JobDetailsView.vue'),
    },
    {
      path: '/account',
      name: 'MyAccount',
      component: () => import('../views/MyAccountView.vue'),
    },
    {
      path: '/admin',
      name: 'Admin',
      component: () => import('../views/AdminView.vue'),
      meta: { admin: true },
    },
    {
      path: '/admin/plugins/new',
      name: 'PluginCreate',
      component: () => import('../views/PluginFormView.vue'),
      meta: { admin: true },
    },
    {
      path: '/admin/plugins/:id/edit',
      name: 'PluginEdit',
      component: () => import('../views/PluginFormView.vue'),
      meta: { admin: true },
    },
    {
      path: '/admin/api-docs',
      name: 'ApiDocs',
      component: () => import('../views/ApiDocsView.vue'),
      meta: { admin: true },
    },
  ],
});

router.beforeEach(async (to) => {
  const store = useAppStore();
  if (!store.initialized) {
    await store.init();
  }
  if (!to.meta.public && !store.isLoggedIn) {
    return { name: 'Login', query: { redirect: to.fullPath } };
  }
  if (to.name === 'Login' && store.isLoggedIn) {
    return { name: 'Home' };
  }
  if (to.meta.admin && !store.isAdmin) {
    return { name: 'Home' };
  }
  return true;
});

export default router;
