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
  {
    path: '/dashboard',
    name: 'dashboard',
    component: () => import('../views/DashboardView.vue'),
    meta: { requiresAuth: true, role: 'customer' },
  },
  {
    path: '/beneficiaries',
    name: 'beneficiaries',
    component: () => import('../views/BeneficiariesView.vue'),
    meta: { requiresAuth: true, role: 'customer' },
  },
  {
    path: '/transfer',
    name: 'transfer',
    component: () => import('../views/TransferView.vue'),
    meta: { requiresAuth: true, role: 'customer' },
  },
  {
    path: '/transactions',
    name: 'transactions',
    component: () => import('../views/TransactionsView.vue'),
    meta: { requiresAuth: true, role: 'customer' },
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

  if (to.name === 'login' && auth.isAuthenticated.value) return auth.homeRoute.value
  if (to.meta.requiresAuth && !auth.isAuthenticated.value) return { name: 'login' }
  if (to.meta.role && auth.role.value !== to.meta.role) return { name: 'forbidden' }
  if (to.name === 'home' && auth.role.value === 'customer') return { name: 'dashboard' }
  return true
})
