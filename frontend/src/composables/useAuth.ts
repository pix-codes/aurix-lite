import { computed, ref } from 'vue'
import { login as loginRequest, me as meRequest } from '../api/auth'
import type { Identity, LoginRequest, Role } from '../types/api'

const TOKEN_KEY = 'aurixpay.token'

const token = ref<string | null>(null)
const identity = ref<Identity | null>(null)
const ready = ref(false)
const loading = ref(false)

function storeToken(next: string | null): void {
  token.value = next
  if (next) sessionStorage.setItem(TOKEN_KEY, next)
  else sessionStorage.removeItem(TOKEN_KEY)
}

function clear(): void {
  storeToken(null)
  identity.value = null
}

async function restore(): Promise<void> {
  if (ready.value) return
  const stored = sessionStorage.getItem(TOKEN_KEY)
  if (!stored) {
    ready.value = true
    return
  }
  storeToken(stored)
  try {
    identity.value = await meRequest()
  } catch {
    clear()
  } finally {
    ready.value = true
  }
}

async function login(credentials: LoginRequest): Promise<Identity> {
  loading.value = true
  try {
    const response = await loginRequest(credentials)
    storeToken(response.token)
    identity.value = await meRequest()
    ready.value = true
    return identity.value
  } catch (error) {
    clear()
    throw error
  } finally {
    loading.value = false
  }
}

function logout(): void {
  clear()
}

export function useAuth() {
  const isAuthenticated = computed(() => token.value !== null)
  const role = computed<Role | null>(() => identity.value?.role ?? null)
  const homeRoute = computed(() => {
    if (role.value === 'customer') return { name: 'dashboard' }
    if (role.value === 'staff') return { name: 'staff-transactions' }
    return { name: 'home' }
  })

  return { token, identity, ready, loading, isAuthenticated, role, homeRoute, login, logout, clear, restore }
}
