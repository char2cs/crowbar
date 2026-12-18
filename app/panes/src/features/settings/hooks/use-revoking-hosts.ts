import { useCallback, useState } from 'react'
import { revokeHost } from '@/features/hosts/lib/pairing/host-revoke'
import type { Host } from '@/features/hosts/types/host'

function withId(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  return new Set(ids).add(id)
}

function withoutId(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(ids)
  next.delete(id)
  return next
}

export function useRevokingHosts(onRemoved: () => void) {
  const [revoking, setRevoking] = useState<ReadonlySet<string>>(() => new Set())

  const revoke = useCallback(
    (host: Host) => {
      if (revoking.has(host.id)) return
      setRevoking((ids) => withId(ids, host.id))
      void revokeHost(host)
        .then((removed) => removed && onRemoved())
        .finally(() => setRevoking((ids) => withoutId(ids, host.id)))
    },
    [revoking, onRemoved],
  )

  return { revoking, revoke }
}
