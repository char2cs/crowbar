import { useEffect, useState } from 'react'
import { getIdentity } from '../api/identity-api'
import { deliverRead } from '../lib/deliver-read'
import { IdentityCache } from '../lib/identity-cache'
import { foundSink } from '../lib/loaded-sink'
import type { IdentityDto } from '../types/identity-dto'
import type { ReadSink } from '../types/read-sink'

const identities = new IdentityCache(getIdentity)

export function resolveIdentity(wsId: string): Promise<IdentityDto | null> {
  return identities.resolve(wsId)
}

function followIdentity(wsId: string, sink: ReadSink<IdentityDto | null>): () => void {
  const watch = { cancelled: false }
  void deliverRead(identities.resolve(wsId), sink, watch)
  return () => {
    watch.cancelled = true
  }
}

export function useCurrentIdentity(wsId: string): IdentityDto | null {
  const [identity, setIdentity] = useState<IdentityDto | null>(() => identities.cached(wsId))

  useEffect(() => followIdentity(wsId, foundSink(setIdentity)), [wsId])

  return identity
}
