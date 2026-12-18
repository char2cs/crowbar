import type { EditorTabContentType } from './editor-tab-content-type'

export interface EditorTabBase {
  id: string
  type: EditorTabContentType
  path?: string
  name: string
  isPinned?: boolean
  isPreview?: boolean
  isUncloseable?: boolean
  workspaceId: string
}
