import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'

vi.mock('../api/auth', () => ({ login: vi.fn(), me: vi.fn() }))

import { login, me } from '../api/auth'
import { ApiError } from '../api/client'
import { useAuth } from '../composables/useAuth'
import LoginView from '../views/LoginView.vue'

const loginMock = vi.mocked(login)
const meMock = vi.mocked(me)

function makeRouter(): Router {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', name: 'login', component: { template: '<div />' } },
      { path: '/home', name: 'home', component: { template: '<div />' } },
      { path: '/dashboard', name: 'dashboard', component: { template: '<div />' } },
    ],
  })
}

async function fillAndSubmit(wrapper: ReturnType<typeof mount>) {
  await wrapper.get('#email').setValue('alice@aurix.test')
  await wrapper.get('#password').setValue('password123')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

describe('LoginView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
    const auth = useAuth()
    auth.clear()
    loginMock.mockResolvedValue({ token: 'token-1', token_type: 'Bearer' })
    meMock.mockResolvedValue({ user_id: 2, role: 'customer' })
  })

  it('signs in and navigates home', async () => {
    const router = makeRouter()
    await router.push('/login')
    await router.isReady()
    const wrapper = mount(LoginView, { global: { plugins: [router] } })

    await fillAndSubmit(wrapper)

    expect(loginMock).toHaveBeenCalledWith({ email: 'alice@aurix.test', password: 'password123' })
    expect(router.currentRoute.value.name).toBe('dashboard')
  })

  it('shows a generic credential error and stays on the form', async () => {
    loginMock.mockRejectedValue(new ApiError(401, 'INVALID_CREDENTIALS', 'invalid credentials'))
    const router = makeRouter()
    await router.push('/login')
    await router.isReady()
    const wrapper = mount(LoginView, { global: { plugins: [router] } })

    await fillAndSubmit(wrapper)

    expect(wrapper.get('[role="alert"]').text()).toContain('Email or password is incorrect.')
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('explains rate limiting', async () => {
    loginMock.mockRejectedValue(new ApiError(429, 'RATE_LIMITED', 'too many attempts'))
    const router = makeRouter()
    await router.push('/login')
    await router.isReady()
    const wrapper = mount(LoginView, { global: { plugins: [router] } })

    await fillAndSubmit(wrapper)

    expect(wrapper.get('[role="alert"]').text()).toContain('wait a minute')
  })

  it('does not call the API while the form is invalid', async () => {
    const router = makeRouter()
    await router.push('/login')
    await router.isReady()
    const wrapper = mount(LoginView, { global: { plugins: [router] } })

    await wrapper.get('form').trigger('submit')

    expect(loginMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Email is required.')
    expect(wrapper.text()).toContain('Password is required.')
  })
})
