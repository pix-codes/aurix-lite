export function formatMinor(amountMinor: number): string {
  const sign = amountMinor < 0 ? '-' : ''
  const absolute = Math.abs(Math.trunc(amountMinor))
  const major = Math.floor(absolute / 100)
  const minor = absolute % 100

  return `${sign}${major}.${String(minor).padStart(2, '0')}`
}
