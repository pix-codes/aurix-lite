import { apiClient } from './client'
import type { TransactionList } from '../types/api'

export interface HistoryQuery {
  page: number
  pageSize: number
  q?: string
}

export function list({ page, pageSize, q }: HistoryQuery): Promise<TransactionList> {
  const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) })
  if (q?.trim()) params.set('q', q.trim())
  return apiClient.get<TransactionList>(`/transactions?${params.toString()}`)
}
