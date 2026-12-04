export interface LoginErrors {
  email?: string
  password?: string
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function validateLogin(email: string, password: string): LoginErrors {
  const errors: LoginErrors = {}
  const normalized = email.trim()

  if (!normalized) errors.email = 'Email is required.'
  else if (!EMAIL_PATTERN.test(normalized)) errors.email = 'Enter a valid email address.'
  if (!password) errors.password = 'Password is required.'

  return errors
}
