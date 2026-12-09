import { useCallback, useEffect, useState } from 'react'
import type { DiffLayout } from '../components/diff-layout'
import type { ReviewView } from '../components/review-view'
import { INITIAL_SESSION, reduceSession } from './reduce-session'
import type { ReviewClient } from './review-client'
import type { ReviewSession } from './review-session'

export function useReviewSession(client: ReviewClient) {
  const [session, setSession] = useState<ReviewSession>(INITIAL_SESSION)
  const { view, diffStyle } = session

  useEffect(
    () => client.onLifecycle((message) => setSession((current) => reduceSession(current, message))),
    [client],
  )

  useEffect(() => client.setState({ view, diffStyle }), [client, view, diffStyle])

  const setView = useCallback((next: ReviewView) => setSession((s) => ({ ...s, view: next })), [])
  const setDiffStyle = useCallback(
    (next: DiffLayout) => setSession((s) => ({ ...s, diffStyle: next })),
    [],
  )
  return { session, setView, setDiffStyle }
}
