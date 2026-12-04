import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuth } from '../composables/useAuth'

const routes: RouteRecordRaw[] = [
  { path: '/', redirect: { name: 'home' } },
  { path: '/login', name: 'login', component: () => import('../views/LoginView.vue') },
  { path: '/forbidden', name: 'forbidden', component: () => import('../views/ForbiddenView.vue') },
  {
    path: '/home',
    name: 'home',
    component: () => import('../views/HomeView.vue'),
    meta: { requiresAuth: true },
  },
  { path: '/:pathMatch(.*)*', redirect: { name: 'home' } },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuth()
  if (!auth.ready.value) await auth.restore()

  if (to.name === 'login' && auth.isAuthenticated.value) return { name: 'home' }
  if (to.meta.requiresAuth && !auth.isAuthenticated.value) return { name: 'login' }
  if (to.meta.role && auth.role.value !== to.meta.role) return { name: 'forbidden' }
  return true
})
