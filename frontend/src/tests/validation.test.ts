import { describe, expect, it } from 'vitest'
import { validateLogin } from '../utils/validation'

describe('validateLogin', () => {
  it('accepts a complete email and password', () => {
    expect(validateLogin(' alice@aurix.test ', 'password123')).toEqual({})
  })

  it('requires both fields', () => {
    expect(validateLogin('', '')).toEqual({
      email: 'Email is required.',
      password: 'Password is required.',
    })
  })

  it('rejects a malformed email', () => {
    expect(validateLogin('alice', 'password123').email).toBe('Enter a valid email address.')
  })
})
