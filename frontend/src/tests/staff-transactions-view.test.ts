import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api/staff', () => ({ list: vi.fn(), review: vi.fn() }))

import { ApiError } from '../api/client'
import { list, review } from '../api/staff'
import type { StaffTransaction } from '../types/api'
import StaffTransactionsView from '../views/StaffTransactionsView.vue'

const listMock = vi.mocked(list)
const reviewMock = vi.mocked(review)

function tx(overrides: Partial<StaffTransaction> = {}): StaffTransaction {
  return {
    id: 'uuid-1',
    reference_number: 'TRF-1',
    source_account_id: 1,
    destination_account_id: 2,
    beneficiary_name: 'Bob Customer',
    amount_minor: 1000,
    currency: 'USD',
    status: 'completed',
    review_status: 'none',
    reviewed_by: null,
    reviewed_at: null,
    created_at: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function result(items: StaffTransaction[] = [tx()], total = items.length) {
  return { items, page: 1, page_size: 20, total }
}

async function mountedView() {
  const wrapper = mount(StaffTransactionsView)
  await flushPromises()
  return wrapper
}

describe('StaffTransactionsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listMock.mockResolvedValue(result())
    reviewMock.mockResolvedValue(tx({ review_status: 'flagged', reviewed_by: 9, reviewed_at: '2026-01-02T00:00:00Z' }))
  })

  it('renders accounts and reviewer fields', async () => {
    listMock.mockResolvedValue(result([tx({ review_status: 'flagged', reviewed_by: 9 })], 1))

    const wrapper = await mountedView()

    expect(wrapper.text()).toContain('1 → 2')
    expect(wrapper.text()).toContain('flagged')
    expect(wrapper.text()).toContain('9')
  })

  it('applies filters with the expected query values', async () => {
    const wrapper = await mountedView()
    await wrapper.get('#staff-from').setValue('2026-01-01')
    await wrapper.get('#staff-to').setValue('2026-01-31')
    await wrapper.get('#staff-status').setValue('completed')
    await wrapper.get('#staff-min').setValue('100')
    await wrapper.get('#staff-max').setValue('5000')

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(listMock).toHaveBeenLastCalledWith({
      page: 1,
      pageSize: 20,
      from: '2026-01-01',
      to: '2026-01-31',
      status: 'completed',
      minAmount: 100,
      maxAmount: 5000,
    })
  })

  it('flags a transfer and patches the row without reloading', async () => {
    const wrapper = await mountedView()

    await wrapper.findAll('tbody button')[0].trigger('click')
    await flushPromises()

    expect(reviewMock).toHaveBeenCalledWith('uuid-1', 'flag')
    expect(wrapper.text()).toContain('flagged')
    expect(listMock).toHaveBeenCalledTimes(1)
  })

  it('explains an invalid transition and refreshes the list', async () => {
    reviewMock.mockRejectedValueOnce(new ApiError(409, 'INVALID_REVIEW_TRANSITION', 'conflict'))
    const wrapper = await mountedView()

    await wrapper.findAll('tbody button')[0].trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('not valid for the current review status')
    expect(listMock).toHaveBeenCalledTimes(2)
  })

  it('blocks a request when the filters are invalid', async () => {
    const wrapper = await mountedView()
    await wrapper.get('#staff-from').setValue('2026-02-01')
    await wrapper.get('#staff-to').setValue('2026-01-01')

    await wrapper.get('form').trigger('submit')

    expect(listMock).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('From date must not be after to date.')
  })

  it('shows an empty state', async () => {
    listMock.mockResolvedValue(result([], 0))

    const wrapper = await mountedView()

    expect(wrapper.text()).toContain('No transactions match these filters.')
  })
})
