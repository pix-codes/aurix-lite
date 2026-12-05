import { apiClient } from './client'
import type { StaffFilters, StaffTransaction, StaffTransactionList } from '../types/api'

export interface StaffQuery extends StaffFilters {
  page: number
  pageSize: number
}

export function list({ page, pageSize, from, to, status, minAmount, maxAmount }: StaffQuery): Promise<StaffTransactionList> {
  const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) })
  if (from) params.set('from', from)
  if (to) params.set('to', to)
  if (status) params.set('status', status)
  if (minAmount !== undefined) params.set('min_amount', String(minAmount))
  if (maxAmount !== undefined) params.set('max_amount', String(maxAmount))
  return apiClient.get<StaffTransactionList>(`/staff/transactions?${params.toString()}`)
}

export function review(id: string, action: 'flag' | 'approve'): Promise<StaffTransaction> {
  return apiClient.patch<StaffTransaction>(`/staff/transactions/${encodeURIComponent(id)}/review`, { action })
}
