import type { EditorTabBase } from '@/features/panes/types/editor/editor-tab-base'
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

export interface ExtensionPageContent extends EditorTabBase {
  type: 'extensionPage'
  extensionId: string
  extensionName: string
  tabId: string
  icon: string
  params: PaneParams
  state?: unknown
}

export interface ExtensionPagePatch {
  title?: string
  state?: unknown
  params?: PaneParams
}

export const pageTypeId = ({ extensionId, tabId }: { extensionId: string; tabId: string }) =>
  `ext.${extensionId}.${tabId}`

export function newExtensionPage(spec: ExtensionPageSpec, id: string): ExtensionPageContent {
  const { title, ...page } = spec
  const path = `ext://${spec.extensionId}/${spec.tabId}/${id}`
  return { ...page, id, path, name: title, isPinned: false, isPreview: false }
}

export function isSamePage(held: ExtensionPageContent, spec: ExtensionPageSpec): boolean {
  return pageTypeId(held) === pageTypeId(spec) && held.params.threadId === spec.params.threadId
}

export function patchExtensionPage(held: ExtensionPageContent, patch: ExtensionPagePatch): void {
  if (patch.title !== undefined) held.name = patch.title
  if (patch.state !== undefined) held.state = patch.state
  if (patch.params !== undefined) held.params = patch.params
}
