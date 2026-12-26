import type { PaneParams } from '@/sdk/pane/pane-params'

export interface ExtensionPageSpec {
  type: 'extensionPage'
  extensionId: string
  extensionName: string
  tabId: string
  title: string
  icon: string
  params: PaneParams
  workspaceId: string
}
