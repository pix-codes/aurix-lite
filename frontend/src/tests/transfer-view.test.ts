import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'

vi.mock('../api/beneficiaries', () => ({ list: vi.fn() }))
vi.mock('../api/transfers', () => ({ create: vi.fn() }))

import { list } from '../api/beneficiaries'
import { ApiError } from '../api/client'
import { create } from '../api/transfers'
import TransferView from '../views/TransferView.vue'

const listMock = vi.mocked(list)
const createMock = vi.mocked(create)
const randomUUID = vi.fn(() => 'key-1')

const bob = {
  id: 3,
  name: 'Bob Customer',
  account_number: '1000000002',
  created_at: '2026-01-01T00:00:00Z',
}

const sent = {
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

async function mountedView(): Promise<VueWrapper> {
  const wrapper = mount(TransferView)
  await flushPromises()
  return wrapper
}

async function fill(wrapper: VueWrapper): Promise<void> {
  await wrapper.get('#transfer-beneficiary').setValue('3')
  await wrapper.get('#transfer-amount').setValue('1000')
}

describe('TransferView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    randomUUID.mockReturnValue('key-1')
    vi.stubGlobal('crypto', { ...globalThis.crypto, randomUUID })
    listMock.mockResolvedValue({ items: [bob] })
    createMock.mockResolvedValue(sent)
  })

  afterEach(() => vi.unstubAllGlobals())

  it('sends cents with the generated key and shows the receipt', async () => {
    const wrapper = await mountedView()
    await fill(wrapper)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMock).toHaveBeenCalledWith(
      { beneficiary_id: 3, amount_minor: 1000, currency_code: 'USD' },
      'key-1',
    )
    expect(wrapper.text()).toContain('TRF-123')
    expect(wrapper.text()).toContain('10.00')
  })

  it('reuses the same key when retrying the same submission', async () => {
    createMock.mockRejectedValueOnce(new ApiError(0, 'NETWORK_ERROR', 'offline'))
    const wrapper = await mountedView()
    await fill(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMock.mock.calls.map((call) => call[1])).toEqual(['key-1', 'key-1'])
  })

  it('explains an idempotency conflict and uses a new key after reset', async () => {
    createMock.mockRejectedValueOnce(new ApiError(409, 'IDEMPOTENCY_CONFLICT', 'conflict'))
    const wrapper = await mountedView()
    await fill(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('different amount')

    randomUUID.mockReturnValue('key-2')
    await wrapper.get('.secondary-button').trigger('click')
    await fill(wrapper)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMock.mock.calls[1][1]).toBe('key-2')
  })

  it('shows the insufficient-funds message from the server', async () => {
    createMock.mockRejectedValueOnce(new ApiError(422, 'INSUFFICIENT_FUNDS', 'low'))
    const wrapper = await mountedView()
    await fill(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('Insufficient balance')
  })

  it('blocks submit while the form is invalid', async () => {
    const wrapper = await mountedView()

    await wrapper.get('form').trigger('submit')

    expect(createMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Choose a beneficiary')
    expect(wrapper.text()).toContain('Amount is required')
  })

  it('shows an empty state when there are no beneficiaries', async () => {
    listMock.mockResolvedValue({ items: [] })

    const wrapper = await mountedView()

    expect(wrapper.text()).toContain('No beneficiaries')
    expect(wrapper.find('form').exists()).toBe(false)
  })
})
