import type { TreeGuideTarget } from '@/components/sidebar/tree-guide/tree-guide-target'
import type { VisibleFileTreeRow } from '../row/visible-file-tree-row'

const isOnActivePath = (activePath: string | undefined, ancestorPath: string) =>
  activePath !== undefined &&
  activePath !== '' &&
  (activePath === ancestorPath ||
    activePath.startsWith(`${ancestorPath}/`) ||
    activePath.startsWith(`${ancestorPath}\\`))

export function getGuideAncestorRows(
  rows: readonly VisibleFileTreeRow[],
  rowIndex: number,
): Array<VisibleFileTreeRow | null> {
  const row = rows[rowIndex]
  if (!row || row.depth === 0) return []

  const nearestFirst = rows.slice(0, rowIndex).reverse()
  return Array.from(
    { length: row.depth },
    (_, depth) => nearestFirst.find((candidate) => candidate.depth === depth) ?? null,
  )
}

function toGuideTarget(
  ancestor: VisibleFileTreeRow | null,
  activePath: string | undefined,
): TreeGuideTarget | null {
  if (!ancestor) return null
  return {
    path: ancestor.file.path,
    name: ancestor.displayName ?? ancestor.file.name,
    isDir: ancestor.file.isDir ?? false,
    isActive: isOnActivePath(activePath, ancestor.file.path),
  }
}

export function computeGuideTargets(
  visibleRows: VisibleFileTreeRow[],
  activePath: string | undefined,
): Array<Array<TreeGuideTarget | null>> {
  return visibleRows.map((_, index) =>
    getGuideAncestorRows(visibleRows, index).map((ancestor) => toGuideTarget(ancestor, activePath)),
  )
}
