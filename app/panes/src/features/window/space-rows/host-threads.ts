import { useMemo } from 'react'
import { useStore } from 'zustand'
import type { EntityState } from '@/core/entities/entity/entity-state'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { readSelect, selectSpaces, selectTrees, useSelect } from '@/core/entities/selection/select'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { entityKey, hostScope } from '@/core/stream/scope/host-scope'
import type { HostThread } from '@/features/window/space-rows/host-thread'
import { spaceRows } from '@/features/window/space-rows/space-rows'
import { resolvedHostOf, useResolvedHost } from '@/lib/host/host-resolve'
import { useLocalOperationsStore } from '@/lib/store/local-operations'

interface Listing {
  spaces: readonly HostedSpace[]
  trees: Readonly<Record<string, TreeRow[]>>
  folders: EntityState['byKind']['folder']
  threads: EntityState['byKind']['thread']
  operations: Parameters<typeof spaceRows>[0]['operations']
}

const NONE: HostThread[] = []
const UNREAD: Listing = { spaces: [], trees: {}, folders: {}, threads: {}, operations: {} }

const newestFirst = (a: HostThread, b: HostThread) => b.createdAt.localeCompare(a.createdAt)

function threadsOfSpace(listing: Listing, { id: spaceId, name, hostId }: HostedSpace) {
  const { folders, threads, operations, trees } = listing
  const tree = trees[spaceId] ?? []
  return spaceRows({ spaceId, hostId, tree, folders, threads, operations, decorations: undefined })
    .flatMap(({ id, kind, label, createdAt = '' }) => {
      if (kind !== 'chat' || !threads[entityKey(hostId, id)]) return []
      return [{ id, name: label.replace(/\s+/g, ' ').trim(), spaceId, space: name, createdAt }]
    })
    .sort(newestFirst)
}

function threadsOn(listing: Listing, hostId: string, firstSpace?: string): HostThread[] {
  const spaces = listing.spaces.filter((space) => space.hostId === hostId)
  const first = spaces.filter(({ id }) => id === firstSpace)
  const others = spaces.filter(({ id }) => id !== firstSpace)
  return [...first, ...others].flatMap((space) => threadsOfSpace(listing, space))
}

function currentListing(): Listing {
  const { folder: folders, thread: threads } = entityStore.getState().byKind
  return {
    spaces: readSelect(selectSpaces),
    trees: readSelect(selectTrees),
    folders,
    threads,
    operations: useLocalOperationsStore.getState().ops,
  }
}

function isFullyRead(spaces: readonly HostedSpace[], hostId: string): boolean {
  const { loaded } = entityStore.getState()
  const held = spaces.filter((space) => space.hostId === hostId)
  const scopes = ['spaces', ...held.map(({ id }) => `space:${id}`)]
  return scopes.every((scope) => loaded[hostScope(hostId, scope)])
}

export function isThreadGone(threadId: string, wsId: string): boolean {
  const hostId = resolvedHostOf({ wsId })
  const listing = currentListing()
  if (!hostId || !isFullyRead(listing.spaces, hostId)) return false
  return !threadsOn(listing, hostId).some(({ id }) => id === threadId)
}

export function useHostThreads(wsId: string | null): HostThread[] {
  const isAsked = wsId !== null
  const hostId = useResolvedHost({ wsId: wsId ?? '' })
  const spaces = useSelect((s) => (isAsked ? selectSpaces(s) : UNREAD.spaces))
  const trees = useSelect((s) => (isAsked ? selectTrees(s) : UNREAD.trees))
  const folders = useStore(entityStore, (s) => (isAsked ? s.byKind.folder : UNREAD.folders))
  const threads = useStore(entityStore, (s) => (isAsked ? s.byKind.thread : UNREAD.threads))
  const operations = useLocalOperationsStore((s) => (isAsked ? s.ops : UNREAD.operations))
  return useMemo(() => {
    if (!wsId || !hostId) return NONE
    return threadsOn({ spaces, trees, folders, threads, operations }, hostId, spaceOfKey(wsId))
  }, [wsId, hostId, spaces, trees, folders, threads, operations])
}
