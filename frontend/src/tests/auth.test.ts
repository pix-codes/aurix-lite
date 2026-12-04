import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('../api/auth', () => ({ login: vi.fn(), me: vi.fn() }))

import { login, me } from '../api/auth'
import { useAuth } from '../composables/useAuth'

const loginMock = vi.mocked(login)
const meMock = vi.mocked(me)

const credentials = { email: 'alice@aurix.test', password: 'password123' }

describe('useAuth', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
    const auth = useAuth()
    auth.clear()
    auth.ready.value = false
    loginMock.mockResolvedValue({ token: 'jwt', token_type: 'Bearer' })
    meMock.mockResolvedValue({ user_id: 2, role: 'customer' })
  })

  it('stores the token and identity after login', async () => {
    const auth = useAuth()
    const identity = await auth.login(credentials)

    expect(identity.role).toBe('customer')
    expect(auth.token.value).toBe('jwt')
    expect(sessionStorage.getItem('aurixpay.token')).toBe('jwt')
    expect(auth.isAuthenticated.value).toBe(true)
  })

  it('leaves no partial session when /me fails after login', async () => {
    meMock.mockRejectedValue(new Error('/me failed'))
    const auth = useAuth()

    await expect(auth.login(credentials)).rejects.toThrow('/me failed')
    expect(auth.token.value).toBeNull()
    expect(sessionStorage.getItem('aurixpay.token')).toBeNull()
  })

  it('restores a stored token by validating it with /me', async () => {
    sessionStorage.setItem('aurixpay.token', 'stored')
    meMock.mockResolvedValue({ user_id: 9, role: 'staff' })
    const auth = useAuth()

    await auth.restore()

    expect(meMock).toHaveBeenCalledOnce()
    expect(auth.role.value).toBe('staff')
    expect(auth.ready.value).toBe(true)
  })

  it('drops an invalid stored token', async () => {
    sessionStorage.setItem('aurixpay.token', 'expired')
    meMock.mockRejectedValue(new Error('401'))
    const auth = useAuth()

    await auth.restore()

    expect(auth.token.value).toBeNull()
    expect(sessionStorage.getItem('aurixpay.token')).toBeNull()
    expect(auth.ready.value).toBe(true)
  })
})
