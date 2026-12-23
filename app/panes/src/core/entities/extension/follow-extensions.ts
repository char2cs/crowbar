import { apiFetch } from '@/lib/api/fetch'
import { reportBackground } from '@/lib/errors/report'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { ContributionCatalogue } from '@/core/entities/extension/contribution'
import { decorationsByTarget, type DecorationSnapshot } from '@/core/entities/extension/decoration'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { hostDirectory } from '@/core/stream/host-directory'
import { hostPorts } from '@/core/stream/host-ports'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { onSignal, watchScope } from '@/core/stream/stream'

interface Followed<T> {
  hostId: string
  scope: string
  signal: string
  path: string
  keep: (answer: T) => void
}

function followRead<T>({ hostId, scope, signal, path, keep }: Followed<T>): () => void {
  let asked = 0
  let kept = 0
  let stopped = false
  const read = () => {
    const turn = ++asked
    const stale = () => stopped || turn < kept
    void apiFetch<T>(path, { method: 'GET' }, undefined, hostId).then(
      (answer) => {
        if (stale()) return
        kept = turn
        keep(answer)
      },
      (error: unknown) => {
        if (!stale()) reportBackground(error, { action: `Extensions ${path}` })
      },
    )
  }
  const stops = [watchScope(hostId, scope, { synced: read }), onSignal(hostId, scope, signal, read)]
  return () => {
    stopped = true
    for (const stop of stops) stop()
  }
}

function followHost(hostId: string): () => void {
  return followRead<ContributionCatalogue>({
    hostId,
    scope: 'spaces',
    signal: 'extension.changed',
    path: '/v1/extensions/contributions',
    keep: ({ extensions }) => extensionStore.getState().keepContributions(hostId, extensions),
  })
}

function followSpace(key: string): () => void {
  const { hostId, id } = splitHostKey(key)
  return followRead<DecorationSnapshot>({
    hostId,
    scope: `space:${id}`,
    signal: 'decorations.changed',
    path: `/v1/spaces/${encodeURIComponent(id)}/decorations`,
    keep: (snapshot) =>
      extensionStore.getState().keepDecorations(hostId, id, decorationsByTarget(snapshot)),
  })
}

function forgetSpace(key: string): void {
  const { hostId, id } = splitHostKey(key)
  extensionStore.getState().forgetSpace(hostId, id)
}

function forgetHost(hostId: string): void {
  extensionStore.getState().forgetHost(hostId)
}

interface Following {
  follow: (key: string) => () => void
  forget: (key: string) => void
}

function keyedFollower({ follow, forget }: Following) {
  const held = new Map<string, () => void>()
  return {
    set(keys: readonly string[]) {
      const wanted = new Set(keys)
      for (const [key, release] of held) {
        if (wanted.has(key)) continue
        held.delete(key)
        release()
        forget(key)
      }
      for (const key of keys) if (!held.has(key)) held.set(key, follow(key))
    },
    stop() {
      for (const release of held.values()) release()
      held.clear()
    },
  }
}

function followedHosts(): string[] {
  const local = hostPorts().hasLocalDaemon() ? [LOCAL_HOST_ID] : []
  const paired = hostDirectory()
    .hosts()
    .map((host) => host.id)
  return [...local, ...paired]
}

export function followExtensions(): () => void {
  const hosts = keyedFollower({ follow: followHost, forget: forgetHost })
  const spaces = keyedFollower({ follow: followSpace, forget: forgetSpace })
  const followHosts = () => hosts.set(followedHosts())
  const followSpaceKeys = () => spaces.set(Object.keys(entityStore.getState().byKind.space))
  followHosts()
  followSpaceKeys()
  const stopHosts = hostDirectory().subscribe(followHosts)
  const stopSpaces = entityStore.subscribe((s, prev) => {
    if (s.byKind.space !== prev.byKind.space) followSpaceKeys()
  })
  return () => {
    stopHosts()
    stopSpaces()
    hosts.stop()
    spaces.stop()
  }
}
