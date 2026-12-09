import { useCallback, useMemo, useState } from 'react'
import { buildThreadActions } from '../lib/review-thread-actions'
import type { IdentityDto } from '../types/identity-dto'
import type { ReviewThreadError } from '../types/review-thread-error'
import { resolveIdentity, useCurrentIdentity } from './use-current-identity'

async function authorOf(wsId: string, known: IdentityDto | null): Promise<string | undefined> {
  const identity = known ?? (await resolveIdentity(wsId))
  return identity?.login || identity?.displayName || undefined
}

export function useReviewThreadActions(wsId: string) {
  const identity = useCurrentIdentity(wsId)
  const [error, setError] = useState<ReviewThreadError | null>(null)

  const actions = useMemo(
    () =>
      buildThreadActions({
        wsId,
        resolveAuthor: () => authorOf(wsId, identity),
        fail: setError,
      }),
    [wsId, identity],
  )
  const clearError = useCallback(() => setError(null), [])

  return { identity, error, clearError, ...actions }
}
