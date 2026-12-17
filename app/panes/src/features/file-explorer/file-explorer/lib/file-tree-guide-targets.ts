import type { TreeGuideTarget } from '@/components/sidebar/tree-guide-target'
import {
  getGuideAncestorRows,
  type VisibleFileTreeRow,
} from '@/features/file-explorer/lib/visible-file-tree-rows'

const isOnActivePath = (activePath: string | undefined, ancestorPath: string) =>
  activePath !== undefined &&
  activePath !== '' &&
  (activePath === ancestorPath ||
    activePath.startsWith(`${ancestorPath}/`) ||
    activePath.startsWith(`${ancestorPath}\\`))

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
