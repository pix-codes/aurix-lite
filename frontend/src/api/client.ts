import type { ApiErrorEnvelope, ErrorBody } from '../types/api'

export const API_BASE = '/api/v1'

interface RequestOptions {
  method?: string
  body?: unknown
  headers?: Record<string, string>
  auth?: 'auto' | 'none'
}

let headerProvider: () => string | null = () => null
let failureHandlers = {
  onUnauthorized: () => {},
  onForbidden: () => {},
}

export function setHeaderProvider(provider: () => string | null): void {
  headerProvider = provider
}

export function setAuthFailureHandlers(handlers: typeof failureHandlers): void {
  failureHandlers = handlers
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly details?: Record<string, unknown>,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

async function readError(response: Response): Promise<ErrorBody> {
  try {
    const envelope = (await response.json()) as ApiErrorEnvelope
    if (envelope?.error?.code && envelope?.error?.message) return envelope.error
  } catch {}
  return {
    code: `HTTP_${response.status}`,
    message: response.statusText || `Request failed (${response.status})`,
  }
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  if (options.auth !== 'none') {
    const token = headerProvider()
    if (token) headers.Authorization = `Bearer ${token}`
  }

  let response: Response
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method: options.method ?? 'GET',
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })
  } catch {
    throw new ApiError(
      0,
      'NETWORK_ERROR',
      'Cannot reach the server. Check that the backend is running and its local certificate is trusted.',
    )
  }

  if (!response.ok) {
    const problem = await readError(response)
    if (response.status === 401 && options.auth !== 'none') failureHandlers.onUnauthorized()
    if (response.status === 403) failureHandlers.onForbidden()
    throw new ApiError(response.status, problem.code, problem.message, problem.details)
  }

  if (response.status === 204) return undefined as T
  return (await response.json()) as T
}

export const apiClient = {
  get: <T>(path: string, options?: Omit<RequestOptions, 'method' | 'body'>) =>
    request<T>(path, { ...options, method: 'GET' }),
  post: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, 'method' | 'body'>) =>
    request<T>(path, { ...options, method: 'POST', body }),
  delete: <T>(path: string, options?: Omit<RequestOptions, 'method' | 'body'>) =>
    request<T>(path, { ...options, method: 'DELETE' }),
  patch: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, 'method' | 'body'>) =>
    request<T>(path, { ...options, method: 'PATCH', body }),
}
