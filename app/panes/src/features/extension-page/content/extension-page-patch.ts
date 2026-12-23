import type { PaneParams } from '@/sdk/pane/pane-params'

export interface ExtensionPagePatch {
  title?: string
  state?: unknown
  params?: PaneParams
}
