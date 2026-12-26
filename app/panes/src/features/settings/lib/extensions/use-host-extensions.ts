import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { holdScope, onSignal, watchScope } from '@/core/stream/stream'
import { applyChange, sendChange } from '@/features/settings/lib/extensions/extension-change'
import type { ExtensionChange } from '@/features/settings/lib/extensions/extension-change'
import { extensionRows } from '@/features/settings/lib/extensions/extension-rows'
import { readExtensions } from '@/features/settings/lib/extensions/extensions-read'
import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { problemOf } from '@/lib/errors/problem/problem'
import { noteDaemonChange } from '@/lib/transport/daemon-changes'

const SPACES_SCOPE = 'spaces'

interface Held {
  read: ExtensionsRead | null
  status: NativeExtensionsSettings['status']
}

type Failures = Readonly<Record<string, string>>

const answered = (read: ExtensionsRead): Held => ({ read, status: 'ready' })
const unanswered = (held: Held): Held => (held.read ? held : { read: null, status: 'failed' })

function followChanges(hostId: string, reload: () => void): () => void {
  const reread = () => {
    noteDaemonChange()
    reload()
  }
  const release = holdScope(hostId, SPACES_SCOPE)
  const stopSignals = onSignal(hostId, SPACES_SCOPE, 'extension.changed', reread)
  const stopWatch = watchScope(hostId, SPACES_SCOPE, { synced: reread })
  return () => {
    stopSignals()
    stopWatch()
    release()
  }
}

function useExtensionsRead(hostId: string) {
  const [held, setHeld] = useState<Held>({ read: null, status: 'loading' })
  const latest = useRef(0)

  const reload = useCallback(() => {
    const seq = ++latest.current
    const apply = (next: (before: Held) => Held) => seq === latest.current && setHeld(next)
    readExtensions(hostId).then(
      (read) => apply(() => answered(read)),
      () => apply(unanswered),
    )
  }, [hostId])

  const commit = useCallback((change: ExtensionChange) => {
    setHeld((before) => (before.read ? answered(applyChange(before.read, change)) : before))
  }, [])

  useEffect(() => {
    const unfollow = followChanges(hostId, reload)
    reload()
    return unfollow
  }, [hostId, reload])

  return { ...held, reload, commit }
}

const without = (failures: Failures, id: string): Failures =>
  Object.fromEntries(Object.entries(failures).filter(([held]) => held !== id))

export function useHostExtensions(hostId: string, host?: string, spaceId?: string) {
  const { read, status, reload, commit } = useExtensionsRead(hostId)
  const [pending, setPending] = useState<ExtensionChange[]>([])
  const [failures, setFailures] = useState<Failures>({})

  const settle = useCallback(
    (done: ExtensionChange) => {
      setPending((before) => before.filter((other) => other !== done))
      reload()
    },
    [reload],
  )

  const change = useCallback(
    (next: ExtensionChange) => {
      const refused = (error: unknown) =>
        setFailures((before) => ({ ...before, [next.id]: problemOf(error).message }))
      setPending((before) => [...before, next])
      setFailures((before) => without(before, next.id))
      sendChange(hostId, next)
        .then(() => commit(next), refused)
        .finally(() => settle(next))
    },
    [hostId, settle, commit],
  )

  const extensions = useMemo(() => {
    if (!read) return []
    return extensionRows(pending.reduce(applyChange, read), { failures, host, spaceId })
  }, [read, pending, failures, host, spaceId])

  return { status, extensions, change }
}
