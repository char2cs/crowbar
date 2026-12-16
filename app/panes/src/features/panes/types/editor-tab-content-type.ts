export type EditorTabContentType =
  | 'editor'
  | 'terminal'
  | 'markdownPreview'
  | 'htmlPreview'
  | 'branchReview'
  | 'browser'
  | 'newTabPage'

export const PANE_CONTENT_TYPES: ReadonlySet<EditorTabContentType> = new Set<EditorTabContentType>([
  'editor',
  'terminal',
  'markdownPreview',
  'htmlPreview',
  'branchReview',
  'browser',
  'newTabPage',
])
