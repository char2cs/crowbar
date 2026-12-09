import { useEffect, useState } from 'react'
import { getIdentity } from '../api/identity-api'
import { deliverRead } from '../lib/deliver-read'
import { IdentityCache } from '../lib/identity-cache'
import { foundSink } from '../lib/loaded-sink'
import type { CurrentIdentity } from '../types/current-identity'
import type { IdentityDto } from '../types/identity-dto'
import type { ReadSink } from '../types/read-sink'

const identities = new IdentityCache(getIdentity)

export function resolveIdentity(wsId: string): Promise<IdentityDto> {
  return identities.resolve(wsId)
}

function followIdentity(wsId: string, sink: ReadSink<IdentityDto | null>): () => void {
  const watch = { cancelled: false }
  void deliverRead(identities.resolve(wsId), sink, watch)
  return () => {
    watch.cancelled = true
  }
}

export function useCurrentIdentity(wsId: string): CurrentIdentity {
  const [identity, setIdentity] = useState<IdentityDto | null>(() => identities.cached(wsId))
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    setFailed(false)
    return followIdentity(
      wsId,
      foundSink(setIdentity, () => setFailed(true)),
    )
  }, [wsId])

  return { identity, failed }
}
