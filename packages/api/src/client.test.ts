import { describe, expect, it, vi } from 'vitest'
import { createApiClient } from './client'
import { ApiError, unwrap } from './error'

function respond(status: number, body: unknown, type = 'application/json') {
  return vi.fn(async (_request: Request) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': type } }))
}

describe('api client', () => {
  it('returns data', async () => {
    const api = createApiClient({ baseUrl: 'http://x', fetch: respond(200, { status: 'ok' }) as typeof fetch })
    await expect(unwrap(api.GET('/healthz'))).resolves.toEqual({ status: 'ok' })
  })

  it('sends a bearer token when one is provided', async () => {
    const fetch = respond(200, { status: 'ok' })
    const api = createApiClient({ baseUrl: 'http://x', fetch: fetch as typeof globalThis.fetch, getToken: () => 'secret' })
    await api.GET('/healthz')
    expect(fetch.mock.calls[0]![0].headers.get('Authorization')).toBe('Bearer secret')
  })

  it('maps problem details to ApiError', async () => {
    const problem = { type: 'about:blank', title: 'Conflict', status: 409, code: 'insufficient_points' }
    const api = createApiClient({ baseUrl: 'http://x', fetch: respond(409, problem, 'application/problem+json') as typeof fetch })
    const error = await unwrap(api.GET('/healthz')).catch((e: unknown) => e)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 409, code: 'insufficient_points' })
  })

  it('maps connection failures', async () => {
    const fetch = vi.fn(async () => { throw new TypeError('failed to fetch') })
    const api = createApiClient({ baseUrl: 'http://x', fetch })
    await expect(unwrap(api.GET('/healthz'))).rejects.toMatchObject({ status: 0, code: 'network' })
  })
})
