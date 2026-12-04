import { apiClient } from './client'
import type { Beneficiary, BeneficiaryList, BeneficiaryRequest } from '../types/api'

export function list(): Promise<BeneficiaryList> {
  return apiClient.get<BeneficiaryList>('/beneficiaries')
}

export function create(body: BeneficiaryRequest): Promise<Beneficiary> {
  return apiClient.post<Beneficiary>('/beneficiaries', body)
}

export function remove(id: number): Promise<void> {
  return apiClient.delete<void>(`/beneficiaries/${id}`)
}
