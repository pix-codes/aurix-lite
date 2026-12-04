import { apiClient } from './client'
import type { Transaction, TransferRequest } from '../types/api'

export function create(body: TransferRequest, idempotencyKey: string): Promise<Transaction> {
  return apiClient.post<Transaction>('/transfers', body, {
    headers: { 'Idempotency-Key': idempotencyKey },
  })
}
