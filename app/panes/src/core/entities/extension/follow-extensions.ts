import { apiFetch } from '@/lib/api/fetch'
import { reportBackground } from '@/lib/errors/report'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import {
  decorationsByTarget,
  type DecorationSnapshot,
} from '@/core/entities/extension/decoration-snapshot'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { hostDirectory } from '@/core/stream/host-directory'
import { hostPorts } from '@/core/stream/host-ports'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { onSignal, watchScope } from '@/core/stream/stream'

interface Catalogue {
  cursor: number
  extensions: ExtensionContribution[]
}

interface Followed<T> {
  hostId: string
  scope: string
  signal: string
  path: string
  keep: (answer: T) => void
}

class LatestRead<T> {
  private asked = 0
  private kept = 0
  private stopped = false

  constructor(private readonly followed: Followed<T>) {}

  readonly read = (): void => {
    const turn = ++this.asked
    const { path, hostId } = this.followed
    void apiFetch<T>(path, { method: 'GET' }, undefined, hostId).then(
      (answer) => this.take(turn, answer),
      (error: unknown) => this.fail(turn, error),
    )
  }

  stop(): void {
    this.stopped = true
  }

  private isStale(turn: number): boolean {
    return this.stopped || turn < this.kept
  }

  private take(turn: number, answer: T): void {
    if (this.isStale(turn)) return
    this.kept = turn
    this.followed.keep(answer)
  }

  private fail(turn: number, error: unknown): void {
    if (this.isStale(turn)) return
    reportBackground(error, { action: `Extensions ${this.followed.path}` })
  }
}

function followRead<T>(followed: Followed<T>): () => void {
  const latest = new LatestRead(followed)
  const { hostId, scope, signal } = followed
  const stops = [
    watchScope(hostId, scope, { synced: latest.read }),
    onSignal(hostId, scope, signal, latest.read),
  ]
  return () => {
    latest.stop()
    stops.forEach((stop) => stop())
  }
}

function followHost(hostId: string): () => void {
  return followRead<Catalogue>({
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

class KeyedFollower {
  private readonly held = new Map<string, () => void>()

  constructor(
    private readonly follow: (key: string) => () => void,
    private readonly forget: (key: string) => void,
  ) {}

  set(keys: readonly string[]): void {
    const wanted = new Set(keys)
    const gone = [...this.held].filter(([key]) => !wanted.has(key))
    gone.forEach(([key, release]) => this.drop(key, release))
    const added = keys.filter((key) => !this.held.has(key))
    added.forEach((key) => this.held.set(key, this.follow(key)))
  }

  stop(): void {
    this.held.forEach((release) => release())
    this.held.clear()
  }

  private drop(key: string, release: () => void): void {
    this.held.delete(key)
    release()
    this.forget(key)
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
  const hosts = new KeyedFollower(followHost, forgetHost)
  const spaces = new KeyedFollower(followSpace, forgetSpace)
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
