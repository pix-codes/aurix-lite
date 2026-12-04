import { describe, expect, it } from 'vitest'
import { validateBeneficiary, validateLogin } from '../utils/validation'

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

describe('validateBeneficiary', () => {
  it('requires both fields', () => {
    expect(validateBeneficiary('', '')).toEqual({
      name: 'Name is required.',
      accountNumber: 'Account number is required.',
    })
  })

  it('accepts trimmed values', () => {
    expect(validateBeneficiary(' Carol ', ' 1000000003 ')).toEqual({})
  })
})
