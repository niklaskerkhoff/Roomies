// Globals that exist in browsers and in React Native. Core is compiled without the DOM
// library, so anything that is not declared here does not type-check.
declare function setTimeout(handler: () => void, ms?: number): number
declare function clearTimeout(id: number | undefined): void
declare function setInterval(handler: () => void, ms?: number): number
declare function clearInterval(id: number | undefined): void

interface WebSocket {
  onopen: (() => void) | null
  onmessage: ((event: { data: unknown }) => void) | null
  onclose: (() => void) | null
  close(): void
}
declare const WebSocket: { new (url: string): WebSocket }
