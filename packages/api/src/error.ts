import type { components } from './schema.gen'

type Problem = components['schemas']['Problem']

/** A failed API call. `code` is stable and maps to an i18n key. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, detail?: string) {
    super(detail ?? code)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

function isProblem(value: unknown): value is Problem {
  return typeof value === 'object' && value !== null && 'code' in value && typeof value.code === 'string'
}

/**
 * Returns the data of an openapi-fetch result or throws an ApiError.
 * A rejected fetch (no connection) becomes an ApiError with code `network`.
 */
export async function unwrap<T>(
  call: Promise<{ data?: T; error?: unknown; response: { ok: boolean; status: number } }>,
): Promise<T> {
  let result
  try {
    result = await call
  } catch {
    throw new ApiError(0, 'network')
  }
  const { data, error, response } = result
  if (response.ok) return data as T
  if (isProblem(error)) throw new ApiError(response.status, error.code, error.detail)
  throw new ApiError(response.status, response.status >= 500 ? 'unavailable' : 'unknown')
}
