import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { queryKeys } from '../queryKeys'
import { connectRealtime } from './client'
import { staleKeys } from './events'

class FakeSocket {
  static all: FakeSocket[] = []
  onopen: (() => void) | null = null
  onmessage: ((event: { data: unknown }) => void) | null = null
  onclose: (() => void) | null = null
  closed = false
  constructor(readonly url: string) {
    FakeSocket.all.push(this)
  }
  close() {
    this.closed = true
    this.onclose?.()
  }
}

beforeEach(() => {
  FakeSocket.all = []
  vi.useFakeTimers()
  vi.stubGlobal('WebSocket', FakeSocket)
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('connectRealtime', () => {
  const start = () => {
    const onMessage = vi.fn()
    const onReconnect = vi.fn()
    const stop = connectRealtime({ url: 'ws://x', onMessage, onReconnect, random: () => 1 })
    return { onMessage, onReconnect, stop }
  }

  it('delivers valid messages only', () => {
    const { onMessage, onReconnect } = start()
    const [socket] = FakeSocket.all
    socket!.onopen!()
    socket!.onmessage!({ data: '{"type":"a"}' })
    socket!.onmessage!({ data: 'garbage' })
    expect(onMessage.mock.calls).toEqual([[{ type: 'a' }]])
    expect(onReconnect).not.toHaveBeenCalled()
  })

  it('reconnects with growing delays and reports the gap', () => {
    const { onReconnect } = start()
    FakeSocket.all[0]!.onopen!()
    for (const [i, delay] of [1000, 2000, 4000, 8000, 16000, 30000, 30000].entries()) {
      FakeSocket.all[i]!.onclose!()
      vi.advanceTimersByTime(delay - 1)
      expect(FakeSocket.all).toHaveLength(i + 1)
      vi.advanceTimersByTime(1)
      expect(FakeSocket.all).toHaveLength(i + 2)
    }
    FakeSocket.all.at(-1)!.onopen!()
    expect(onReconnect).toHaveBeenCalledTimes(1)
    FakeSocket.all.at(-1)!.onclose!()
    vi.advanceTimersByTime(1000)
    expect(FakeSocket.all).toHaveLength(9)
  })

  it('stops for good', () => {
    const { stop } = start()
    stop()
    vi.advanceTimersByTime(60_000)
    expect(FakeSocket.all).toHaveLength(1)
    expect(FakeSocket.all[0]!.closed).toBe(true)
  })
})

describe('staleKeys', () => {
  it('maps events to the queries of their household', () => {
    expect(staleKeys({ type: 'shopping.changed', householdId: 'h1', payload: {} })).toEqual([queryKeys.shopping('h1')])
    expect(staleKeys({ type: 'task.completed', householdId: 'h1' })).toContainEqual(queryKeys.tasks('h1'))
  })

  it('ignores anything else', () => {
    for (const message of [null, 'x', {}, { type: 'new.event', householdId: 'h1' }, { type: 'toString', householdId: 'h1' }]) {
      expect(staleKeys(message)).toEqual([])
    }
  })
})
