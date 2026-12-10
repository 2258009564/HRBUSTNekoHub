import { createRouter, createWebHashHistory } from 'vue-router'
import { setUnauthorizedHandler } from '../api/client'
import { useAdminAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('../views/LoginView.vue') },
    {
      path: '/',
      component: () => import('../layouts/AdminLayout.vue'),
      meta: { requiresAdmin: true },
      children: [
        { path: '', redirect: { name: 'dashboard' } },
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('../views/DashboardView.vue'),
          meta: { title: '概览看板' },
        },
        {
          path: 'reports',
          name: 'reports',
          component: () => import('../views/ReportsView.vue'),
          meta: { title: '举报审核' },
        },
        {
          path: 'moderation',
          name: 'moderation',
          component: () => import('../views/ModerationView.vue'),
          meta: { title: '审核与隐藏' },
        },
        {
          path: 'audit-logs',
          name: 'audit-logs',
          component: () => import('../views/AuditLogView.vue'),
          meta: { title: '审计日志' },
        },
        {
          path: 'featured',
          name: 'featured',
          component: () => import('../views/FeaturedView.vue'),
          meta: { title: '精选管理' },
        },
        {
          path: 'announcements',
          name: 'announcements',
          component: () => import('../views/AnnouncementsView.vue'),
          meta: { title: '公告与站内信' },
        },
        {
          path: 'materials',
          name: 'materials',
          component: () => import('../views/MaterialsView.vue'),
          meta: { title: '资料管理' },
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('../views/UsersView.vue'),
          meta: { title: '用户认证与禁言' },
        },
        {
          path: 'buckets',
          name: 'buckets',
          component: () => import('../views/BucketsView.vue'),
          meta: { title: 'R2 多号池' },
        },
        {
          path: 'courses',
          name: 'courses',
          component: () => import('../views/CoursesImportView.vue'),
          meta: { title: '课程与共享管理' },
        },
        {
          path: 'account',
          name: 'account',
          component: () => import('../views/AccountSettingsView.vue'),
          meta: { title: '账户设置' },
        },
      ],
    },
    ...(import.meta.env.DEV
      ? [{ path: '/m3', name: 'm3-gallery', component: () => import('../m3/GalleryView.vue') }]
      : []),
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue'),
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAdminAuthStore()
  if (!auth.initialized) {
    await auth.fetchMe()
  }
  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { name: 'login' }
  }
  if (to.name === 'login' && auth.isAdmin) {
    return { name: 'dashboard' }
  }
  return true
})

setUnauthorizedHandler(() => {
  const auth = useAdminAuthStore()
  if (!auth.token) return
  auth.logout()
  router.push({ name: 'login' })
})

export default router
