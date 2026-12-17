import type { AppFile } from '@/features/file-system/types/app-file'

export function findFileInTree(tree: AppFile[], path: string): AppFile | null {
  for (const node of tree) {
    if (node.path === path) return node
    const found = node.children ? findFileInTree(node.children, path) : null
    if (found) return found
  }
  return null
}
