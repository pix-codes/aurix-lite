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
