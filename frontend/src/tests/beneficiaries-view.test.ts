import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../api/beneficiaries', () => ({ list: vi.fn(), create: vi.fn(), remove: vi.fn() }))

import { create, list, remove } from '../api/beneficiaries'
import { ApiError } from '../api/client'
import BeneficiariesView from '../views/BeneficiariesView.vue'

const listMock = vi.mocked(list)
const createMock = vi.mocked(create)
const removeMock = vi.mocked(remove)

const bob = {
  id: 1,
  name: 'Bob Customer',
  account_number: '1000000002',
  created_at: '2026-01-01T00:00:00Z',
}

async function mountedView() {
  const wrapper = mount(BeneficiariesView)
  await flushPromises()
  return wrapper
}

describe('BeneficiariesView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listMock.mockResolvedValue({ items: [bob] })
    createMock.mockResolvedValue(bob)
    removeMock.mockResolvedValue(undefined)
  })

  it('lists the existing beneficiaries', async () => {
    const wrapper = await mountedView()

    expect(wrapper.text()).toContain('Bob Customer')
    expect(wrapper.text()).toContain('1000000002')
  })

  it('adds a beneficiary and clears the form', async () => {
    createMock.mockResolvedValue({
      id: 2,
      name: 'Carol',
      account_number: '1000000003',
      created_at: '2026-01-01T00:00:00Z',
    })
    const wrapper = await mountedView()
    await wrapper.get('#beneficiary-name').setValue(' Carol ')
    await wrapper.get('#beneficiary-account').setValue('1000000003')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createMock).toHaveBeenCalledWith({ name: 'Carol', account_number: '1000000003' })
    expect(wrapper.get<HTMLInputElement>('#beneficiary-name').element.value).toBe('')
    expect(wrapper.text()).toContain('Carol')
  })

  it('explains a duplicate beneficiary without adding it', async () => {
    createMock.mockRejectedValue(new ApiError(409, 'DUPLICATE_BENEFICIARY', 'duplicate'))
    const wrapper = await mountedView()
    await wrapper.get('#beneficiary-name').setValue('Bob Customer')
    await wrapper.get('#beneficiary-account').setValue('1000000002')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('already in your list')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
  })

  it('asks for confirmation before deleting', async () => {
    const wrapper = await mountedView()
    await wrapper.get('[aria-label="Delete Bob Customer"]').trigger('click')

    expect(removeMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Delete Bob Customer?')

    await wrapper.get('.danger-button').trigger('click')
    await flushPromises()

    expect(removeMock).toHaveBeenCalledWith(1)
    expect(wrapper.text()).not.toContain('Bob Customer')
  })
})
