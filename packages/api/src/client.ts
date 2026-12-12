import createClient, { type Client, type ClientOptions } from 'openapi-fetch'
import type { paths } from './schema.gen'

export type ApiClient = Client<paths>

export interface ApiClientOptions {
  /** Origin of the API. Empty for same-origin requests (web). */
  baseUrl?: string
  /** Bearer token for clients without cookies (React Native). */
  getToken?: () => string | null | Promise<string | null>
  fetch?: ClientOptions['fetch']
}

/** Creates the typed client. Cookies are used unless `getToken` yields a token. */
export function createApiClient({ baseUrl = '', getToken, fetch }: ApiClientOptions = {}): ApiClient {
  const client = createClient<paths>({ baseUrl, fetch, credentials: 'same-origin' })
  if (getToken) {
    client.use({
      async onRequest({ request }) {
        const token = await getToken()
        if (token) request.headers.set('Authorization', `Bearer ${token}`)
        return request
      },
    })
  }
  return client
}
