import { describe, expect, it } from 'vitest'
import { formatMinor } from '../utils/money'

describe('formatMinor', () => {
  it('formats whole units with two decimals', () => {
    expect(formatMinor(1000)).toBe('10.00')
    expect(formatMinor(100000)).toBe('1000.00')
  })

  it('pads single-digit minor units', () => {
    expect(formatMinor(1)).toBe('0.01')
    expect(formatMinor(12345)).toBe('123.45')
  })

  it('formats zero and negative amounts without float rounding', () => {
    expect(formatMinor(0)).toBe('0.00')
    expect(formatMinor(-1000)).toBe('-10.00')
  })
})
