import { describe, expect, it } from 'vitest'
import { validateBeneficiary, validateLogin, validateTransfer } from '../utils/validation'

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

describe('validateTransfer', () => {
  it('requires a beneficiary and a positive amount', () => {
    expect(validateTransfer(null, '')).toEqual({
      beneficiary: 'Choose a beneficiary.',
      amount: 'Amount is required.',
    })
  })

  it('rejects non-integer and out-of-bounds amounts', () => {
    expect(validateTransfer(3, '10.00').amount).toBe('Enter a whole number of cents.')
    expect(validateTransfer(3, '0').amount).toContain('between 1 and 100000000')
    expect(validateTransfer(3, '100000001').amount).toContain('between 1 and 100000000')
  })

  it('accepts the smallest and largest allowed amounts', () => {
    expect(validateTransfer(3, '1')).toEqual({})
    expect(validateTransfer(3, '100000000')).toEqual({})
  })
})
