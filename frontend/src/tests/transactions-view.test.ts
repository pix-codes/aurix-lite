import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api/transactions', () => ({ list: vi.fn() }))

import { ApiError } from '../api/client'
import { list } from '../api/transactions'
import TransactionsView from '../views/TransactionsView.vue'

const listMock = vi.mocked(list)

const transaction = {
  id: 'aed7cdeb-6f50-40f2-8645-63b927dfd40c',
  reference_number: 'TRF-123',
  beneficiary_name: 'Bob Customer',
  amount_minor: 1000,
  currency: 'USD',
  status: 'completed' as const,
  review_status: 'none' as const,
  direction: 'debit' as const,
  created_at: '2026-01-01T00:00:00Z',
}

function result(items = [transaction], total = items.length) {
  return { items, page: 1, page_size: 20, total }
}

async function mountedView() {
  const wrapper = mount(TransactionsView)
  await flushPromises()
  return wrapper
}

describe('TransactionsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listMock.mockResolvedValue(result())
  })

  it('renders rows and pagination metadata', async () => {
    const wrapper = await mountedView()

    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.text()).toContain('Page 1 of 1 (1 total)')
  })

  it('submits the search query and returns to page one', async () => {
    const wrapper = await mountedView()
    listMock.mockResolvedValueOnce(result([], 0))
    await wrapper.get('#history-q').setValue('Bob')

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(listMock).toHaveBeenLastCalledWith({ page: 1, pageSize: 20, q: 'Bob' })
    expect(wrapper.text()).toContain('No transactions match your search.')
  })

  it('offers an explicit fallback when search is unavailable', async () => {
    const wrapper = await mountedView()
    listMock.mockRejectedValueOnce(new ApiError(503, 'SEARCH_UNAVAILABLE', 'down'))
    await wrapper.get('#history-q').setValue('Bob')

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('temporarily unavailable')

    await wrapper.get('.search-form .secondary-button').trigger('click')
    await flushPromises()

    expect(listMock).toHaveBeenLastCalledWith({ page: 1, pageSize: 20, q: '' })
  })

  it('loads the next page when Next is clicked', async () => {
    listMock.mockResolvedValue(result([transaction, transaction], 45))
    const wrapper = await mountedView()

    await wrapper.findAll('.pagination button')[1].trigger('click')
    await flushPromises()

    expect(listMock).toHaveBeenLastCalledWith({ page: 2, pageSize: 20, q: '' })
  })

  it('shows the no-transactions state without a query', async () => {
    listMock.mockResolvedValue(result([], 0))

    const wrapper = await mountedView()

    expect(wrapper.text()).toContain('No transactions yet.')
  })
})
