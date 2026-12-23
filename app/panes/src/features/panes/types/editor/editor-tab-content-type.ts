export type EditorTabContentType =
  | 'editor'
  | 'terminal'
  | 'markdownPreview'
  | 'htmlPreview'
  | 'browser'
  | 'newTabPage'
  | 'extensionPage'

export const PANE_CONTENT_TYPES: readonly EditorTabContentType[] = Object.freeze([
  'editor',
  'terminal',
  'markdownPreview',
  'htmlPreview',
  'browser',
  'newTabPage',
  'extensionPage',
])
