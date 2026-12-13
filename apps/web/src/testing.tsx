import { CoreProvider, createApiClient, createQueryClient, type PushAdapter } from '@roomies/core'
import { createI18n } from '@roomies/i18n'
import { QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { I18nextProvider, initReactI18next } from 'react-i18next'
import { MemoryRouter } from 'react-router'

// jsdom has no canvas; sprites are simply not drawn in component tests.
HTMLCanvasElement.prototype.getContext = () => null

export type Routes = Record<string, unknown>
/** Route value for an error answer. */
export class Problem {
  constructor(readonly status: number, readonly code: string, readonly headers: Record<string, string> = {}) {}
}
export interface RecordedRequest { route: string; body: unknown }

/**
 * Renders with all providers against a fake API. `routes` maps "METHOD /path" (below /api/v1)
 * to a response body or a promise of one; unknown routes answer 401 like a request without a session.
 */
export function renderApp(ui: ReactNode, { path = '/', routes = {}, push }: { path?: string; routes?: Routes; push?: PushAdapter } = {}) {
  const requests: RecordedRequest[] = []
  const fetch = async (request: Request) => {
    const route = `${request.method} ${new URL(request.url).pathname.replace('/api/v1', '')}`
    const text = await request.text()
    requests.push({ route, body: text ? JSON.parse(text) : undefined })
    const body = route in routes ? await routes[route] : new Problem(401, 'unauthenticated')
    if (body instanceof Problem) {
      const { status, code, headers } = body
      return new Response(JSON.stringify({ type: 'about:blank', title: code, status, code }), { status, headers: { 'Content-Type': 'application/problem+json', ...headers } })
    }
    return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }
  const storage = new Map<string, string>()
  const services = {
    push,
    api: createApiClient({ baseUrl: 'http://api.test', fetch }),
    storage: {
      getItem: (k: string) => storage.get(k) ?? null,
      setItem: (k: string, v: string) => void storage.set(k, v),
      removeItem: (k: string) => void storage.delete(k),
    },
  }
  const result = render(
    <I18nextProvider i18n={createI18n((i) => i.use(initReactI18next))}>
      <QueryClientProvider client={createQueryClient()}>
        <CoreProvider services={services}>
          <MemoryRouter initialEntries={[path]}>{ui}</MemoryRouter>
        </CoreProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  )
  return { ...result, requests }
}
