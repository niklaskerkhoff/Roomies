export interface RealtimeOptions {
  url: string
  onMessage(data: unknown): void
  /** Called when the connection is back after an interruption; events may have been missed. */
  onReconnect(): void
  /** Random number in [0, 1) that spreads reconnects of many clients. */
  random?: () => number
}

const FIRST_DELAY_MS = 1_000
const MAX_DELAY_MS = 30_000

/** Keeps a WebSocket open until the returned function is called. */
export function connectRealtime({ url, onMessage, onReconnect, random = Math.random }: RealtimeOptions): () => void {
  let socket: WebSocket | undefined
  let timer: ReturnType<typeof setTimeout> | undefined
  let failures = 0
  let interrupted = false
  let stopped = false

  const open = () => {
    const current = new WebSocket(url)
    socket = current
    current.onopen = () => {
      failures = 0
      if (interrupted) onReconnect()
      interrupted = false
    }
    current.onmessage = ({ data }) => {
      if (stopped || typeof data !== 'string') return
      try {
        onMessage(JSON.parse(data))
      } catch {
        // not a message of this protocol
      }
    }
    current.onclose = () => {
      if (stopped) return
      interrupted = true
      const delay = Math.min(FIRST_DELAY_MS * 2 ** failures, MAX_DELAY_MS)
      failures++
      timer = setTimeout(open, delay * (0.5 + random() / 2))
    }
  }
  open()

  return () => {
    stopped = true
    clearTimeout(timer)
    socket?.close()
  }
}
