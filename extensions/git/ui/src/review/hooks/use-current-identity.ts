import { useEffect, useState } from 'react'
import { getIdentity, type IdentityDTO } from '../api/identity-api'

const cache = new Map<string, IdentityDTO>()
const inFlight = new Map<string, Promise<IdentityDTO | null>>()

export async function resolveIdentity(wsId: string): Promise<IdentityDTO | null> {
  const cached = cache.get(wsId)
  if (cached) return cached
  const pending = inFlight.get(wsId)
  if (pending) return pending
  const promise = getIdentity(wsId)
    .then((result) => {
      cache.set(wsId, result)
      return result
    })
    .catch(() => null)
    .finally(() => inFlight.delete(wsId))
  inFlight.set(wsId, promise)
  return promise
}

export function useCurrentIdentity(wsId: string): IdentityDTO | null {
  const [identity, setIdentity] = useState<IdentityDTO | null>(() => cache.get(wsId) ?? null)

  useEffect(() => {
    let cancelled = false
    void resolveIdentity(wsId).then((result) => {
      if (!cancelled && result) setIdentity(result)
    })
    return () => {
      cancelled = true
    }
  }, [wsId])

  return identity
}
