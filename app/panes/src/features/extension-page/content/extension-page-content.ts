import type { EditorTabBase } from '@/features/panes/types/editor/editor-tab-base'
import type { PaneParams } from '@/sdk/pane/pane-params'

export interface ExtensionPageContent extends EditorTabBase {
  type: 'extensionPage'
  extensionId: string
  extensionName: string
  tabId: string
  icon: string
  params: PaneParams
  state?: unknown
}
