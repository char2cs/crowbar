import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'

export function tabAriaLabel(buffer: PaneContent): string {
  const unsaved = isEditorContent(buffer) && buffer.isDirty ? ' (unsaved)' : ''
  const pinned = buffer.isPinned ? ' (pinned)' : ''
  const preview = buffer.isPreview ? ' (preview)' : ''
  return `${buffer.name}${unsaved}${pinned}${preview}`
}
