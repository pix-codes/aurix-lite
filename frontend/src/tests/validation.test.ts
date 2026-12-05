import { describe, expect, it } from 'vitest'
import { validateBeneficiary, validateLogin, validateStaffFilters, validateTransfer } from '../utils/validation'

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

describe('validateStaffFilters', () => {
  const empty = { from: '', to: '', minAmount: '', maxAmount: '' }

  it('accepts empty filters and valid bounds', () => {
    expect(validateStaffFilters(empty)).toEqual({})
    expect(validateStaffFilters({ from: '2026-01-01', to: '2026-01-31', minAmount: '100', maxAmount: '5000' })).toEqual({})
  })

  it('rejects reversed dates and amounts', () => {
    const errors = validateStaffFilters({
      from: '2026-02-01',
      to: '2026-01-01',
      minAmount: '500',
      maxAmount: '100',
    })
    expect(errors.from).toBe('From date must not be after to date.')
    expect(errors.minAmount).toBe('Minimum must not exceed maximum.')
  })

  it('rejects malformed dates and negative amounts', () => {
    const errors = validateStaffFilters({ ...empty, from: '01/01/2026', minAmount: '-1' })
    expect(errors.from).toBe('Use YYYY-MM-DD.')
    expect(errors.minAmount).toBe('Use a non-negative whole number of cents.')
  })
})
