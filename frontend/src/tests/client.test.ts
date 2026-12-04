import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const fetchMock = vi.fn()

import { login, me } from '../api/auth'
import { getDashboard } from '../api/dashboard'
import { setHeaderProvider } from '../api/client'

function response(body: unknown) {
  return { ok: true, status: 200, json: async () => body }
}

describe('versioned API paths', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.stubGlobal('fetch', fetchMock)
    setHeaderProvider(() => 'jwt')
  })

  afterEach(() => vi.unstubAllGlobals())

  it('sends login and identity requests to /api/v1', async () => {
    fetchMock.mockResolvedValueOnce(response({ token: 'jwt', token_type: 'Bearer' }))
    await login({ email: 'alice@aurix.test', password: 'password123' })

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/auth/login',
      expect.objectContaining({ method: 'POST' }),
    )
    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBeUndefined()

    fetchMock.mockResolvedValueOnce(response({ user_id: 2, role: 'customer' }))
    await me()
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/auth/me',
      expect.objectContaining({ headers: expect.objectContaining({ Authorization: 'Bearer jwt' }) }),
    )
  })

  it('sends business requests to /api/v1 with the Bearer header', async () => {
    fetchMock.mockResolvedValueOnce(response({ account: {}, recent_transactions: [] }))

    await getDashboard()

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/dashboard',
      expect.objectContaining({ headers: expect.objectContaining({ Authorization: 'Bearer jwt' }) }),
    )
  })
})
