import type { EditorTabBase } from '../editor/editor-tab-base'

export interface BrowserContent extends EditorTabBase {
  type: 'browser'
  url: string
  title?: string
  loading?: boolean
}
