import { useEffect, useState } from 'react'
import { useCore } from '../context'
import { dayIn } from '../logic/days'
import { useHousehold } from './household'

/** The current time, updated every minute. */
export function useNow(): Date {
  const { clock } = useCore()
  const [now, setNow] = useState(() => clock.now())
  useEffect(() => {
    const id = setInterval(() => setNow(clock.now()), 60_000)
    return () => clearInterval(id)
  }, [clock])
  return now
}

/** The current day in the timezone of the household. */
export function useToday(): string {
  const now = useNow()
  return dayIn(now, useHousehold().data?.timezone ?? 'Europe/Berlin')
}
