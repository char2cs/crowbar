import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey } from '@/core/stream/scope/host-scope'

export interface RowFacts {
  folder?: Folder
  decorations: NonNullable<SpaceDecorations['folder']>[string]
}

interface Records {
  spaceId: string
  hostId: string
  folders: EntityState['byKind']['folder']
  decorations: SpaceDecorations | undefined
}

type FolderById = (id: string) => Folder | undefined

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
  return { folder, decorations: decorationsOf(records.decorations, rowId, folder) }
}

export function rowFactsOf(records: Records): (row: TreeRow) => RowFacts {
  const byId: FolderById = (id) => records.folders[entityKey(records.hostId, id)]?.data
  const lookups = { records, byId, keyed: keyedByThread(records) }
  return (row) => factsFor(lookups, row.id)
}
