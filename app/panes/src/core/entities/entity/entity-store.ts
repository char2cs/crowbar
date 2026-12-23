import { createStore } from 'zustand'
import { registerScopeKind } from '@/core/stream/stream'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'
import { entityKey, hostScope, splitHostKey } from '@/core/stream/scope/host-scope'
import type { Frame } from '@/core/frame'
import { forgetLocalOperation, forgetUnstreamedReplies } from '@/lib/store/local-operations'
import type { Operation } from '@/core/entities/operation/operation'
import type { EntityData } from '@/core/entities/entity/entity-data'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { StoredKind } from '@/core/entities/entity/stored-kind'
import type { Versioned } from '@/core/entities/versioned'

export const entityStore = createStore<EntityState>()(() => ({
  epochs: {},
  byKind: {
    operation: {},
    space: {},
    chat: {},
    thread: {},
    folder: {},
    telemetry: {},
    presence: {},
  },
  members: {},
  fresh: {},
  synced: {},
  loaded: {},
}))

const FRAME_ENTITY = 'entity'
const FRAME_SYNCED = 'synced'

type EntityFrame = Extract<Frame, { t: typeof FRAME_ENTITY }>
type ByKind = EntityState['byKind']
type Members = EntityState['members']

interface HeardFrame {
  hostId: string
  f: EntityFrame
}

function isStored(kind: string): kind is StoredKind {
  return Object.hasOwn(entityStore.getState().byKind, kind)
}

function without<T>(record: Record<string, T>, key: string): Record<string, T> {
  const next = { ...record }
  delete next[key]
  return next
}

function withoutEntity(byKind: ByKind, kind: StoredKind, key: string): ByKind {
  return { ...byKind, [kind]: without<unknown>(byKind[kind], key) } as ByKind
}

function mark(s: EntityState, scope: string, member: string): Partial<EntityState> {
  const members = { ...s.members, [scope]: { ...s.members[scope], [member]: true as const } }
  if (!s.fresh[scope]) return { members }
  return {
    members,
    fresh: { ...s.fresh, [scope]: { ...s.fresh[scope], [member]: true as const } },
  }
}

function unmarkEverywhere(members: Members, key: string): Members {
  return Object.fromEntries(
    Object.entries(members).map(([scope, keys]) => [scope, without(keys, key)]),
  )
}

function payload(s: EntityState, { hostId, f }: HeardFrame): unknown {
  const snapshot = !s.synced[hostScope(hostId, f.scope)]
  if (f.kind === 'operation' && snapshot) return { ...(f.data as Operation), snapshot: true }
  return f.data
}

function removeEntity(s: EntityState, kind: StoredKind, key: string): EntityState {
  if (!s.byKind[kind][key]) return s
  return {
    ...s,
    byKind: withoutEntity(s.byKind, kind, key),
    members: unmarkEverywhere(s.members, `${kind}:${key}`),
  }
}

function withFrame(s: EntityState, heard: HeardFrame): EntityState {
  const { hostId, f } = heard
  const kind = f.kind
  if (!isStored(kind)) return s
  const key = entityKey(hostId, f.id)
  if (f.gone) return removeEntity(s, kind, key)
  const marked = { ...s, ...mark(s, hostScope(hostId, f.scope), `${kind}:${key}`) }
  const held = s.byKind[kind][key]
  const isStale = held !== undefined && f.v !== undefined && f.v <= held.v
  if (isStale) return marked
  const next = { v: f.v ?? held?.v ?? 0, data: payload(s, heard) } as Versioned<
    EntityData[typeof kind]
  >
  return { ...marked, byKind: { ...s.byKind, [kind]: { ...s.byKind[kind], [key]: next } } }
}

function settleOperations(frames: readonly HeardFrame[]): void {
  for (const { f } of frames) {
    if (f.kind === 'operation' && !f.gone) forgetLocalOperation(f.id, (f.data as Operation).version)
  }
}

export function applyEntityFrame(hostId: string, f: EntityFrame): void {
  if (!isStored(f.kind)) return
  entityStore.setState((s) => withFrame(s, { hostId, f }))
  settleOperations([{ hostId, f }])
}

const snapshots = createStore<{ rows: Readonly<Record<string, HeardFrame[]>> }>()(() => ({
  rows: {},
}))

function dropRows(wanted: (scope: string) => boolean): void {
  snapshots.setState((s) => ({
    rows: Object.fromEntries(Object.entries(s.rows).filter(([scope]) => !wanted(scope))),
  }))
}

function heardEntity(hostId: string, f: EntityFrame): void {
  const rows = snapshots.getState().rows[hostScope(hostId, f.scope)]
  if (!rows) return applyEntityFrame(hostId, f)
  rows.push({ hostId, f })
}

function beginSnapshot(hostId: string, bare: string): void {
  const scope = hostScope(hostId, bare)
  snapshots.setState((s) => ({ rows: { ...s.rows, [scope]: [] } }))
  entityStore.setState((s) => ({
    fresh: { ...s.fresh, [scope]: {} },
    synced: without(s.synced, scope),
  }))
}

function splitMember(member: string): [string, string] {
  const colon = member.indexOf(':')
  return [member.slice(0, colon), member.slice(colon + 1)]
}

const heldByAnyScope = (members: Members, member: string) =>
  Object.values(members).some((keys) => keys[member])

interface AbsentRow {
  member: string
  kind: StoredKind
  key: string
}

function absentRows(s: EntityState, scope: string, members: Members): AbsentRow[] {
  return Object.keys(s.members[scope] ?? {}).flatMap((member) => {
    const [kind, key] = splitMember(member)
    return heldByAnyScope(members, member) || !isStored(kind) ? [] : [{ member, kind, key }]
  })
}

function pruneAbsent(s: EntityState, scope: string) {
  const seen = s.fresh[scope] ?? s.members[scope]
  const members = { ...s.members, [scope]: { ...seen } }
  const byKind = absentRows(s, scope, members).reduce(
    (acc, { kind, key }) => withoutEntity(acc, kind, key),
    s.byKind,
  )
  return { byKind, members }
}

function settled(s: EntityState, scope: string): Partial<EntityState> {
  return {
    ...pruneAbsent(s, scope),
    fresh: without(s.fresh, scope),
    synced: { ...s.synced, [scope]: true },
    loaded: s.loaded[scope] ? s.loaded : { ...s.loaded, [scope]: true },
  }
}

function applySynced(hostId: string, bare: string): void {
  const scope = hostScope(hostId, bare)
  const rows = snapshots.getState().rows[scope] ?? []
  dropRows((held) => held === scope)
  entityStore.setState((held) => settled(rows.reduce(withFrame, held), scope))
  settleOperations(rows)
}

export function forgetScope(hostId: string, bare: string): void {
  const scope = hostScope(hostId, bare)
  dropRows((held) => held === scope)
  entityStore.setState((s) => withoutScope(s, scope))
}

function withoutScope(s: EntityState, scope: string) {
  const { byKind, members } = pruneAbsent({ ...s, fresh: { ...s.fresh, [scope]: {} } }, scope)
  const fresh = without(s.fresh, scope)
  const synced = without(s.synced, scope)
  const loaded = without(s.loaded, scope)
  return { byKind, members: without(members, scope), fresh, synced, loaded }
}

const ofHost = (hostId: string, key: string) => splitHostKey(key).hostId === hostId

type Mapper = (key: string, held: Versioned<unknown>) => unknown

function mapKind(records: Record<string, Versioned<unknown>>, map: Mapper) {
  const mapped = Object.entries(records).map(([key, held]) => [key, map(key, held)] as const)
  return Object.fromEntries(mapped.filter(([, value]) => value !== undefined))
}

function mapRecords(byKind: ByKind, map: Mapper): ByKind {
  const kinds = Object.entries(byKind).map(([kind, records]) => [
    kind,
    mapKind(records as Record<string, Versioned<unknown>>, map),
  ])
  return Object.fromEntries(kinds) as unknown as ByKind
}

function resetForEpoch(hostId: string, epoch: string): void {
  entityStore.setState((s) => {
    if (s.epochs[hostId] === epoch) return s
    const byKind = mapRecords(s.byKind, (key, held) =>
      ofHost(hostId, key) ? { v: 0, data: held.data } : held,
    )
    return { epochs: { ...s.epochs, [hostId]: epoch }, byKind }
  })
}

function withoutHostKeys<T>(record: Record<string, T>, hostId: string): Record<string, T> {
  return Object.fromEntries(Object.entries(record).filter(([key]) => !ofHost(hostId, key)))
}

function forgetHost(hostId: string): void {
  dropRows((scope) => ofHost(hostId, scope))
  entityStore.setState((s) => ({
    epochs: without(s.epochs, hostId),
    byKind: mapRecords(s.byKind, (key, held) => (ofHost(hostId, key) ? undefined : held)),
    members: withoutHostKeys(s.members, hostId),
    fresh: withoutHostKeys(s.fresh, hostId),
    synced: withoutHostKeys(s.synced, hostId),
    loaded: withoutHostKeys(s.loaded, hostId),
  }))
}

function forgetStreamedReplies(): void {
  const ops = Object.keys(entityStore.getState().byKind.operation)
  const streamed = new Set(ops.map((key) => splitHostKey(key).id))
  forgetUnstreamedReplies((id) => streamed.has(id))
}

const snapshotHandler: ScopeKindHandler = {
  subscribed: beginSnapshot,
  frame(hostId, f) {
    if (f.t === FRAME_ENTITY) return heardEntity(hostId, f)
    if (f.t === FRAME_SYNCED) applySynced(hostId, f.scope)
  },
}

registerScopeKind('spaces', { ...snapshotHandler, epoch: resetForEpoch, forget: forgetHost })
registerScopeKind('space', snapshotHandler)

registerScopeKind('operations', {
  subscribed: beginSnapshot,
  frame(hostId, f) {
    if (f.t === FRAME_ENTITY) return heardEntity(hostId, f)
    if (f.t !== FRAME_SYNCED) return
    applySynced(hostId, f.scope)
    forgetStreamedReplies()
  },
})

export function entityOf<K extends StoredKind>(
  s: EntityState,
  kind: K,
  hostId: string,
  id: string,
): EntityData[K] | undefined {
  return (s.byKind[kind] as Record<string, Versioned<EntityData[K]>>)[entityKey(hostId, id)]?.data
}

type Held<K extends StoredKind> = Record<string, Versioned<EntityData[K]>>

function patched<K extends StoredKind>(
  held: Held<K>,
  patches: Readonly<Record<string, Partial<EntityData[K]>>>,
) {
  const before: Held<K> = {}
  const after: Held<K> = {}
  const next = { ...held }
  for (const [key, patch] of Object.entries(patches)) {
    const record = held[key]
    if (!record) continue
    before[key] = record
    after[key] = next[key] = { v: record.v, data: { ...record.data, ...patch } }
  }
  return { next, before, after }
}

function restored<K extends StoredKind>(held: Held<K>, before: Held<K>, after: Held<K>) {
  const next = { ...held }
  for (const [key, record] of Object.entries(before)) {
    if (held[key] === after[key]) next[key] = record
  }
  return next
}

export function patchEntities<K extends StoredKind>(
  kind: K,
  patches: Readonly<Record<string, Partial<EntityData[K]>>>,
): () => void {
  if (Object.keys(patches).length === 0) return () => {}
  let before: Held<K> = {}
  let after: Held<K> = {}
  entityStore.setState((s) => {
    const result = patched(s.byKind[kind] as Held<K>, patches)
    before = result.before
    after = result.after
    return { byKind: { ...s.byKind, [kind]: result.next } }
  })
  return () =>
    entityStore.setState((s) => ({
      byKind: { ...s.byKind, [kind]: restored(s.byKind[kind] as Held<K>, before, after) },
    }))
}

export function dropEntity(kind: StoredKind, key: string): () => void {
  const { byKind, members } = entityStore.getState()
  const held = (byKind[kind] as Record<string, Versioned<unknown>>)[key]
  if (!held) return () => {}
  entityStore.setState((s) => removeEntity(s, kind, key))
  return () => entityStore.setState((s) => reinstated(s, kind, { key, held, members }))
}

interface Dropped {
  key: string
  held: Versioned<unknown>
  members: Members
}

function reinstated(s: EntityState, kind: StoredKind, { key, held, members }: Dropped) {
  if (key in s.byKind[kind]) return s
  return {
    byKind: { ...s.byKind, [kind]: { ...s.byKind[kind], [key]: held } },
    members: remarked(s.members, members, `${kind}:${key}`),
  }
}

function remarked(now: Members, before: Members, member: string): Members {
  const next = { ...now }
  for (const [scope, keys] of Object.entries(before)) {
    if (keys[member]) next[scope] = { ...next[scope], [member]: true }
  }
  return next
}

export type { EntityState } from '@/core/entities/entity/entity-state'
