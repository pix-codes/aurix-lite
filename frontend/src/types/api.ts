export type Role = 'customer' | 'staff'

export type Direction = 'debit' | 'credit'
export type TransactionStatus = 'pending' | 'completed' | 'failed'
export type ReviewStatus = 'none' | 'flagged' | 'approved'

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

export interface Account {
  number: string
  currency: string
  balance_minor: number
}

export interface Transaction {
  id: string
  reference_number: string
  beneficiary_name: string
  amount_minor: number
  currency: string
  status: TransactionStatus
  review_status: ReviewStatus
  direction: Direction
  created_at: string
}

export interface Dashboard {
  account: Account
  recent_transactions: Transaction[]
}

export interface Beneficiary {
  id: number
  name: string
  account_number: string
  created_at: string
}

export interface BeneficiaryRequest {
  name: string
  account_number: string
}

export interface BeneficiaryList {
  items: Beneficiary[]
}

export interface TransferRequest {
  beneficiary_id: number
  amount_minor: number
  currency_code: 'USD'
}

export interface TransactionList {
  items: Transaction[]
  page: number
  page_size: number
  total: number
}

export interface StaffTransaction {
  id: string
  reference_number: string
  source_account_id: number
  destination_account_id: number
  beneficiary_name: string
  amount_minor: number
  currency: string
  status: TransactionStatus
  review_status: ReviewStatus
  reviewed_by: number | null
  reviewed_at: string | null
  created_at: string
}

export interface StaffTransactionList {
  items: StaffTransaction[]
  page: number
  page_size: number
  total: number
}

export interface StaffFilters {
  from?: string
  to?: string
  status?: TransactionStatus
  minAmount?: number
  maxAmount?: number
}

export interface ErrorBody {
  code: string
  message: string
  details?: Record<string, unknown>
}

export interface ApiErrorEnvelope {
  error: ErrorBody
}
