import { apiClient } from './client'
import type { Dashboard } from '../types/api'

export function getDashboard(): Promise<Dashboard> {
  return apiClient.get<Dashboard>('/dashboard')
}
