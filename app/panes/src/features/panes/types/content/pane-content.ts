import type { ExtensionPageContent } from '@/features/extension-page/content/extension-page-content'
import type { BrowserContent } from './browser-content'
import type { EditorContent } from '../editor/editor-content'
import type { HtmlPreviewContent } from './html-preview-content'
import type { MarkdownPreviewContent } from './markdown-preview-content'
import type { NewTabPageContent } from './new-tab-page-content'
import type { TerminalContent } from './terminal-content'

export type PaneContent =
  | EditorContent
  | TerminalContent
  | MarkdownPreviewContent
  | HtmlPreviewContent
  | BrowserContent
  | NewTabPageContent
  | ExtensionPageContent

const VIRTUAL_TYPES: readonly PaneContent['type'][] = [
  'terminal',
  'browser',
  'newTabPage',
  'extensionPage',
]

export function isEditorContent(c: PaneContent): c is EditorContent {
  return c.type === 'editor'
}

export function isPersistableContent(c: PaneContent): c is EditorContent {
  return isEditorContent(c) && !c.isVirtual
}

export function hasUnsavedEdits(c: PaneContent): boolean {
  return isEditorContent(c) && c.isDirty
}

export function isVirtualContent(c: PaneContent): boolean {
  if (VIRTUAL_TYPES.includes(c.type)) return true
  return isEditorContent(c) && c.isVirtual
}
