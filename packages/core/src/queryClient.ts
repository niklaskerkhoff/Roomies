import { ApiError } from '@roomies/api'
import { QueryClient } from '@tanstack/react-query'

/** Query client with retries for connection problems only; client errors are final. */
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        retry: (count, error) => count < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      },
    },
  })
}
