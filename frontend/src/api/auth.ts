import { apiClient } from './client'
import type { Identity, LoginRequest, LoginResponse } from '../types/api'

export function login(body: LoginRequest): Promise<LoginResponse> {
  return apiClient.post<LoginResponse>('/auth/login', body, { auth: 'none' })
}

export function me(): Promise<Identity> {
  return apiClient.get<Identity>('/auth/me')
}
