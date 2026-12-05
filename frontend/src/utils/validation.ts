export interface LoginErrors {
  email?: string
  password?: string
}

export interface BeneficiaryErrors {
  name?: string
  accountNumber?: string
}

export interface TransferErrors {
  beneficiary?: string
  amount?: string
}

export const MIN_AMOUNT_MINOR = 1
export const MAX_AMOUNT_MINOR = 100_000_000

export interface StaffFilterErrors {
  from?: string
  to?: string
  minAmount?: string
  maxAmount?: string
}

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function validateLogin(email: string, password: string): LoginErrors {
  const errors: LoginErrors = {}
  const normalized = email.trim()

  if (!normalized) errors.email = 'Email is required.'
  else if (!EMAIL_PATTERN.test(normalized)) errors.email = 'Enter a valid email address.'
  if (!password) errors.password = 'Password is required.'

  return errors
}

export function validateBeneficiary(name: string, accountNumber: string): BeneficiaryErrors {
  const errors: BeneficiaryErrors = {}

  if (!name.trim()) errors.name = 'Name is required.'
  if (!accountNumber.trim()) errors.accountNumber = 'Account number is required.'

  return errors
}

export function validateTransfer(beneficiaryId: number | null, amountMinor: string): TransferErrors {
  const errors: TransferErrors = {}

  if (beneficiaryId === null) errors.beneficiary = 'Choose a beneficiary.'

  const amount = amountMinor.trim()
  if (!amount) {
    errors.amount = 'Amount is required.'
  } else if (!/^\d+$/.test(amount)) {
    errors.amount = 'Enter a whole number of cents.'
  } else {
    const value = Number(amount)
    if (!Number.isSafeInteger(value) || value < MIN_AMOUNT_MINOR || value > MAX_AMOUNT_MINOR) {
      errors.amount = 'Amount must be between 1 and 100000000 cents (0.01–1000000.00 USD).'
    }
  }

  return errors
}

export function validateStaffFilters(filters: {
  from: string
  to: string
  minAmount: string
  maxAmount: string
}): StaffFilterErrors {
  const errors: StaffFilterErrors = {}

  if (filters.from && !DATE_PATTERN.test(filters.from)) errors.from = 'Use YYYY-MM-DD.'
  if (filters.to && !DATE_PATTERN.test(filters.to)) errors.to = 'Use YYYY-MM-DD.'
  if (filters.from && filters.to && filters.from > filters.to) {
    errors.from = 'From date must not be after to date.'
  }

  const min = filters.minAmount.trim()
  const max = filters.maxAmount.trim()
  if (min && !/^\d+$/.test(min)) errors.minAmount = 'Use a non-negative whole number of cents.'
  if (max && !/^\d+$/.test(max)) errors.maxAmount = 'Use a non-negative whole number of cents.'
  if (!errors.minAmount && !errors.maxAmount && min && max && Number(min) > Number(max)) {
    errors.minAmount = 'Minimum must not exceed maximum.'
  }

  return errors
}
