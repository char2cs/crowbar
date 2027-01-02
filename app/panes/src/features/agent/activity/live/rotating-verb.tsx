import { useEffect, useState } from 'react'
import { VERB_ROTATION_MS, verbAt } from '@/features/agent/activity/lib/verbs'

export function RotatingVerb() {
  const [tick, setTick] = useState(0)
  useEffect(() => {
    const timer = window.setInterval(() => setTick((n) => n + 1), VERB_ROTATION_MS)
    return () => window.clearInterval(timer)
  }, [])
  return (
    <>
      <span className="sr-only">Working</span>
      <span aria-hidden="true">{`${verbAt(tick)}…`}</span>
    </>
  )
}
