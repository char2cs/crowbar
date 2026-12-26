import type { DraftTarget } from '@/entries/document/draft-target'
import type { ChatPlacement } from '../chat-placement'

export interface PaneGroup {
  id: string
  type: 'group'
  chatId: string | null
  runnerId: string | null
  workspaceId?: string | null
  draft?: DraftTarget
  placement?: ChatPlacement
  editorTabIds: string[]
  activeEditorTabId: string | null
  editorOpen: boolean
  chatSelected?: boolean
  locked?: boolean
  viewId: string | null
}
