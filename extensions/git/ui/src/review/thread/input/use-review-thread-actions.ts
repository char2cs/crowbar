import { useCallback, useMemo, useState } from 'react'
import { buildThreadActions } from './review-thread-actions'
import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewThreadError } from '@/review/thread/model/review-thread-error'
import { resolveIdentity, useCurrentIdentity } from '@/review/identity/use-current-identity'

async function authorOf(wsId: string, known: IdentityDto | null): Promise<string | undefined> {
  const identity = known ?? (await resolveIdentity(wsId).catch(() => null))
  return identity?.login || identity?.displayName || undefined
}

export function useReviewThreadActions(wsId: string) {
  const { identity, failed: identityFailed } = useCurrentIdentity(wsId)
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

  return { identity, identityFailed, error, clearError, ...actions }
}
