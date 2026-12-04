import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api/dashboard', () => ({ getDashboard: vi.fn() }))

import { getDashboard } from '../api/dashboard'
import { ApiError } from '../api/client'
import DashboardView from '../views/DashboardView.vue'

const getDashboardMock = vi.mocked(getDashboard)

function transaction(id: string, amountMinor: number, direction: 'debit' | 'credit') {
  return {
    id,
    reference_number: `REF-${id}`,
    beneficiary_name: 'Bob Customer',
    amount_minor: amountMinor,
    currency: 'USD',
    status: 'completed' as const,
    review_status: 'none' as const,
    direction,
    created_at: '2026-01-01T00:00:00Z',
  }
}

describe('DashboardView', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows the balance and each recent transaction with its direction', async () => {
    getDashboardMock.mockResolvedValue({
      account: { number: '1000000001', currency: 'USD', balance_minor: 100000 },
      recent_transactions: [transaction('1', 1000, 'debit'), transaction('2', 2500, 'credit')],
    })

    const wrapper = mount(DashboardView)
    await flushPromises()

    expect(wrapper.text()).toContain('1000.00')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.text()).toContain('−10.00')
    expect(wrapper.text()).toContain('+25.00')
    expect(wrapper.text()).toContain('Balance may be briefly out of date')
  })

  it('shows an empty state when there are no transactions', async () => {
    getDashboardMock.mockResolvedValue({
      account: { number: '1000000001', currency: 'USD', balance_minor: 0 },
      recent_transactions: [],
    })

    const wrapper = mount(DashboardView)
    await flushPromises()

    expect(wrapper.text()).toContain('No transactions yet.')
  })

  it('offers a retry when the account is missing', async () => {
    getDashboardMock.mockRejectedValue(new ApiError(404, 'ACCOUNT_NOT_FOUND', 'account not found'))

    const wrapper = mount(DashboardView)
    await flushPromises()

    expect(wrapper.text()).toContain('not available right now')
    expect(wrapper.get('button').text()).toBe('Retry')
  })
})
