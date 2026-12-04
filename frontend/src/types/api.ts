export type Role = 'customer' | 'staff'

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  token: string
  token_type: string
}

export interface Identity {
  user_id: number
  role: Role
}

export interface ErrorBody {
  code: string
  message: string
  details?: Record<string, unknown>
}

export interface ApiErrorEnvelope {
  error: ErrorBody
}
