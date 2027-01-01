import { useEffect, useState } from 'react'
import { followComputer } from '@/frame/follow-computer'
import { getIdentity } from '@/review/identity/identity-api'
import { deliverRead } from '@/review/read/deliver-read'
import { IdentityCache } from './identity-cache'
import { foundSink } from '@/review/read/loaded-sink'
import type { CurrentIdentity } from './current-identity'
import type { IdentityDto } from './identity-dto'
import type { ReadSink } from '@/review/read/read-sink'

const identities = new IdentityCache(getIdentity)

export function resolveIdentity(wsId: string): Promise<IdentityDto> {
  return identities.resolve(wsId)
}

function followIdentity(wsId: string, sink: ReadSink<IdentityDto | null>): () => void {
  const watch = { cancelled: false }
  const load = () => void deliverRead(identities.resolve(wsId), sink, watch)
  load()
  const stop = followComputer(load)
  return () => {
    watch.cancelled = true
    stop()
  }
}

export function useCurrentIdentity(wsId: string): CurrentIdentity {
  const [current, setCurrent] = useState<CurrentIdentity>(() => ({
    identity: identities.cached(wsId),
    failed: false,
  }))

  useEffect(() => {
    setCurrent(({ identity }) => ({ identity, failed: false }))
    const sink = foundSink<IdentityDto>(
      (identity) => setCurrent({ identity, failed: false }),
      () => setCurrent(({ identity }) => ({ identity, failed: true })),
    )
    return followIdentity(wsId, sink)
  }, [wsId])

  return current
}
