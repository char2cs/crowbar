import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import { onHostRemoved } from '@/features/hosts/host-config-store'
import { registerThreadRecall } from '@/lib/host/thread-recall'
import { commit, getDB } from '@/lib/persistence/idb/idb'
import type { PlacementRecord } from '@/lib/persistence/layout/placement-record'
import { WriteQueue } from '@/lib/persistence/idb/write-queue'

type Placed = PlacementRecord['kind']
const THREAD: Placed = 'thread'
const KINDS: readonly Placed[] = [THREAD, 'space']
const STORE = 'host-placements'
const SEP = '\u0000'

interface Change {
  put: PlacementRecord[]
  del: PlacementRecord[]
}

const holderKey = (kind: Placed, id: string) => `${kind}${SEP}${id}`

const recordOf = (hostId: string, kind: Placed, id: string): PlacementRecord => ({
  key: `${hostId}${SEP}${kind}${SEP}${id}`,
  hostId,
  kind,
  id,
})

function placedAt(s: EntityState, kind: Placed, key: string): PlacementRecord {
  const { hostId, id } = splitHostKey(key)
  const record = recordOf(hostId, kind, id)
  const spaceId = kind === THREAD ? s.byKind.thread[key]?.data.spaceId : undefined
  return spaceId === undefined ? record : { ...record, spaceId }
}

function onlyIn(s: EntityState, other: EntityState, kind: Placed): PlacementRecord[] {
  return Object.keys(s.byKind[kind]).flatMap((key) =>
    key in other.byKind[kind] ? [] : [placedAt(s, kind, key)],
  )
}

function landedHosts(s: EntityState, prev: EntityState): string[] {
  if (s.loaded === prev.loaded && s.byKind.space === prev.byKind.space) return []
  const hostIds = new Set(Object.keys(s.loaded).map((scope) => splitHostKey(scope).hostId))
  return [...hostIds].filter((h) => isHostSynced(s, h) && !isHostSynced(prev, h))
}

async function writeChange({ put, del }: Change): Promise<void> {
  const tx = (await getDB()).transaction(STORE, 'readwrite')
  const write = () =>
    Promise.all([...put.map((r) => tx.store.put(r)), ...del.map((r) => tx.store.delete(r.key))])
  await commit(tx, write)
}

async function deleteHostRows(hostId: string): Promise<void> {
  const tx = (await getDB()).transaction(STORE, 'readwrite')
  const write = async () => {
    const keys = await tx.store.index('hostId').getAllKeys(hostId)
    await Promise.all(keys.map((k) => tx.store.delete(k)))
  }
  await commit(tx, write)
}

class Placements {
  private held = new Map<string, Set<string>>()
  private spaces = new Map<string, string>()
  private readonly queue = new WriteQueue()

  async hydrate(): Promise<void> {
    this.held = new Map()
    this.spaces = new Map()
    const rows = await getDB()
      .then((db) => db.getAll(STORE))
      .catch(() => [])
    rows.forEach((r) => this.remember(r))
  }

  hostOf(kind: Placed, id: string): string | null {
    const [only, ...more] = this.held.get(holderKey(kind, id)) ?? []
    return only !== undefined && more.length === 0 ? only : null
  }

  spaceOf(threadId: string): string | null {
    return this.spaces.get(holderKey(THREAD, threadId)) ?? null
  }

  sync(s: EntityState, prev: EntityState): void {
    const kinds = KINDS.filter((kind) => s.byKind[kind] !== prev.byKind[kind])
    const listed = landedHosts(s, prev).flatMap((hostId) => this.heldBy(hostId))
    const change: Change = {
      put: kinds.flatMap((kind) => onlyIn(s, prev, kind).filter((r) => !this.isHeld(r))),
      del: [
        ...kinds.flatMap((kind) => onlyIn(prev, s, kind)),
        ...listed.filter((r) => !s.byKind[r.kind][entityKey(r.hostId, r.id)]),
      ],
    }
    change.put.forEach((r) => this.remember(r))
    change.del.forEach((r) => this.unremember(r))
    if (change.put.length === 0 && change.del.length === 0) return
    void this.queue.push(() => writeChange(change))
  }

  forgetHost(hostId: string): void {
    this.heldBy(hostId).forEach((r) => this.unremember(r))
    void this.queue.push(() => deleteHostRows(hostId))
  }

  private remember({ kind, id, hostId, spaceId }: PlacementRecord): void {
    const k = holderKey(kind, id)
    this.held.set(k, (this.held.get(k) ?? new Set()).add(hostId))
    if (spaceId !== undefined) this.spaces.set(k, spaceId)
  }

  private unremember({ kind, id, hostId }: PlacementRecord): void {
    const k = holderKey(kind, id)
    this.held.get(k)?.delete(hostId)
    if (this.held.get(k)?.size !== 0) return
    this.held.delete(k)
    this.spaces.delete(k)
  }

  private isHeld({ kind, id, hostId, spaceId }: PlacementRecord): boolean {
    const k = holderKey(kind, id)
    const sameSpace = spaceId === undefined || this.spaces.get(k) === spaceId
    return sameSpace && this.held.get(k)?.has(hostId) === true
  }

  private heldBy(hostId: string): PlacementRecord[] {
    return [...this.held].flatMap(([k, hosts]) => {
      if (!hosts.has(hostId)) return []
      const at = k.indexOf(SEP)
      return [recordOf(hostId, k.slice(0, at) as Placed, k.slice(at + SEP.length))]
    })
  }
}

const placements = new Placements()

export function hydrateHostPlacements(): Promise<void> {
  return placements.hydrate()
}

export function persistedHostOf(kind: Placed, id: string): string | null {
  return placements.hostOf(kind, id)
}

function persistedThread(id: string): { hostId: string; spaceId: string } | null {
  const hostId = placements.hostOf(THREAD, id)
  const spaceId = placements.spaceOf(id)
  return hostId === null || spaceId === null ? null : { hostId, spaceId }
}

export function startHostPlacementCache(): () => void {
  const sync = (s: EntityState, prev: EntityState) => placements.sync(s, prev)
  registerThreadRecall(persistedThread)
  sync(entityStore.getState(), entityStore.getInitialState())
  return entityStore.subscribe(sync)
}

onHostRemoved((hostId) => placements.forgetHost(hostId))
