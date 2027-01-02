import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { Folder } from '@/core/entities/wire/folder'
import { nearestOwned, type RowFacts } from '@/features/window/space-rows/row-facts'
import { levelsOf, type Levels } from '@/features/window/space-rows/removal/levels'
import type { RemovalRecords } from '@/features/window/space-rows/removal/removal-records'
import { folderOf, removalsOf } from '@/features/window/space-rows/removal/removal-rules'
import { takenBelow } from '@/features/window/space-rows/removal/swept-rows'

type Facts = ReadonlyMap<string, RowFacts>

interface Removed {
  records: RemovalRecords
  facts: Facts
  byId: ReadonlyMap<string, TreeRow>
  gone: ReadonlySet<string>
}

function goneAbove(removed: Removed, { parentId }: TreeRow): TreeRow[] {
  const parent = parentId ? removed.byId.get(parentId) : undefined
  if (!parent || !removed.gone.has(parent.id)) return []
  return [parent, ...goneAbove(removed, parent)]
}

function rowOfFolder(removed: Removed, id: string | undefined): string | undefined {
  const folder = folderOf(removed.records, id)
  if (folder?.detached) return rowOfFolder(removed, folder.parentId)
  return [folder?.forThread, folder?.id].find((held) => held && removed.byId.has(held))
}

function branchOf({ records }: Removed, id: string | undefined): string | undefined {
  return nearestOwned((at) => folderOf(records, at), folderOf(records, id))?.id
}

function hangsOnAThread({ facts }: Removed, top: TreeRow): boolean {
  const held = facts.get(top.id)
  return !held?.folder && held?.thread?.parentThreadId === top.parentId
}

function staysBeside(removed: Removed, gone: TreeRow, folder: Folder): boolean {
  const filed = removed.facts.get(gone.id)?.thread?.folderId
  return !filed || branchOf(removed, filed) === branchOf(removed, folder.parentId)
}

function returnsTo(removed: Removed, row: TreeRow): string | undefined {
  const folder = removed.facts.get(row.id)?.folder
  const [parent, ...further] = goneAbove(removed, row)
  if (!folder || !parent) return undefined
  const top = further.at(-1) ?? parent
  const keepsPlace = hangsOnAThread(removed, top) || staysBeside(removed, parent, folder)
  return keepsPlace ? undefined : rowOfFolder(removed, folder.parentId)
}

function settled(removed: Removed, tree: readonly TreeRow[]): TreeRow[] {
  const homes = new Map(tree.map((row) => [row.id, returnsTo(removed, row)]))
  const staying = tree.filter((row) => !homes.get(row.id))
  const returning = tree.flatMap((row) => {
    const parentId = homes.get(row.id)
    return parentId ? [{ ...row, parentId, order: Number.MAX_SAFE_INTEGER }] : []
  })
  return [...staying, ...returning]
}

function standing(
  levels: Levels<TreeRow>,
  gone: ReadonlySet<string>,
  id: string | null,
): TreeRow[] {
  return (levels.get(id) ?? []).flatMap((row) =>
    gone.has(row.id) ? standing(levels, gone, row.id) : [row],
  )
}

function rowsBelow(
  levels: Levels<TreeRow>,
  gone: ReadonlySet<string>,
  id: string | null,
): TreeRow[] {
  return standing(levels, gone, id).flatMap((row, order) => [
    { ...row, parentId: id, order },
    ...rowsBelow(levels, gone, row.id),
  ])
}

export function rowsLeft(
  tree: readonly TreeRow[],
  facts: Facts,
  records: RemovalRecords,
): readonly TreeRow[] {
  const removals = removalsOf(records)
  if (removals.size === 0) return tree
  const levels = levelsOf(tree)
  const taken = [...removals].flatMap(([id, takes]) => takenBelow(levels, facts, id, takes))
  const gone = new Set([...removals.keys(), ...taken.map((row) => row.id)])
  const byId = new Map(tree.map((row) => [row.id, row]))
  const removed = { records, facts, byId, gone }
  return rowsBelow(levelsOf(settled(removed, tree)), gone, null)
}
