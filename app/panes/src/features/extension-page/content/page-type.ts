import type { ExtensionPageContent } from '@/features/extension-page/content/extension-page-content'
import type { ExtensionPagePatch } from '@/features/extension-page/content/extension-page-patch'
import type { ExtensionPageSpec } from '@/features/extension-page/content/extension-page-spec'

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
