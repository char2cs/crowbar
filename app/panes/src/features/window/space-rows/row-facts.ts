import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import { rowBadges } from '@/features/window/space-rows/row-decorations'

export interface RowFacts {
  folder?: Folder
  thread?: Thread
  owner: string | null
  ownerOff: boolean
  ready: boolean
  failed: boolean
  locked: boolean
  decorations: NonNullable<SpaceDecorations['folder']>[string]
}

interface Records {
  spaceId: string
  hostId: string
  folders: EntityState['byKind']['folder']
  threads: EntityState['byKind']['thread']
  decorations: SpaceDecorations | undefined
}

type FolderById = (id: string) => Folder | undefined

const MAX_DEPTH = 64

const ownerOf = (folder: Folder | undefined) =>
  folder && folder.owner && folder.owner !== 'user' ? folder.owner : null

export function nearestOwned(
  byId: FolderById,
  at: Folder | undefined,
  depth = 0,
): Folder | undefined {
  if (!at || depth >= MAX_DEPTH) return undefined
  if (ownerOf(at)) return at
  return nearestOwned(byId, at.parentId ? byId(at.parentId) : undefined, depth + 1)
}

function keyedByThread({ spaceId, hostId, folders }: Records): Map<string, Folder> {
  const attached = Object.entries(folders).flatMap(([key, { data }]) => {
    const here = key === entityKey(hostId, data.id) && data.spaceId === spaceId
    return here && data.forThread && !data.detached ? [[data.forThread, data] as const] : []
  })
  return new Map(attached)
}

interface Lookups {
  records: Records
  byId: FolderById
  keyed: ReadonlyMap<string, Folder>
}

function decorationsOf(
  held: SpaceDecorations | undefined,
  rowId: string,
  folder: Folder | undefined,
): RowFacts['decorations'] {
  const onFolder = folder ? (held?.folder?.[folder.id] ?? []) : []
  const onThread = rowId !== folder?.id ? (held?.thread?.[rowId] ?? []) : []
  return [...onFolder, ...onThread]
}

function factsFor({ records, byId, keyed }: Lookups, rowId: string): RowFacts {
  const folder = keyed.get(rowId) ?? byId(rowId)
  const thread = records.threads[entityKey(records.hostId, rowId)]?.data
  const decorations = decorationsOf(records.decorations, rowId, folder)
  const startId = folder?.id ?? thread?.folderId
  const owned = nearestOwned(byId, startId ? byId(startId) : undefined)
  return {
    folder,
    thread,
    owner: ownerOf(folder),
    ownerOff: owned ? !owned.enabled : false,
    ready: Boolean(folder ?? thread) && folder?.state.kind !== 'busy',
    failed: folder?.state.kind === 'failed',
    locked: rowBadges(decorations).some((badge) => badge.lead),
    decorations,
  }
}

export function rowFactsOf(records: Records): (row: TreeRow) => RowFacts {
  const byId: FolderById = (id) => records.folders[entityKey(records.hostId, id)]?.data
  const lookups = { records, byId, keyed: keyedByThread(records) }
  return (row) => factsFor(lookups, row.id)
}
