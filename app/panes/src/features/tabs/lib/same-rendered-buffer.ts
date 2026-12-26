import type { PaneContent } from '@/features/panes/types/content/pane-content'

export function sameRenderedBuffer(a: PaneContent, b: PaneContent): boolean {
  if (a === b) return true
  if (
    a.id !== b.id ||
    a.type !== b.type ||
    a.name !== b.name ||
    a.path !== b.path ||
    a.isPinned !== b.isPinned ||
    a.isPreview !== b.isPreview ||
    a.isUncloseable !== b.isUncloseable
  ) {
    return false
  }
  if (a.type === 'editor' && b.type === 'editor') {
    return a.isDirty === b.isDirty
  }
  return true
}
