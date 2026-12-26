import type { OpenEditorTabSpec } from '@/features/panes/types/editor/open-editor-tab-spec'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import type { PendingClose } from '@/features/panes/types/view/pending-close'
import type { ExtensionPagePatch } from '@/features/extension-page/content/extension-page-patch'
import type { DocumentRef } from '@/lib/api/document/documents'

export interface BufferActions {
  openContent(spec: OpenEditorTabSpec, opts?: { paneId?: string; replaceTabId?: string }): string
  closeBuffer(id: string): void
  renameBuffer(id: string, name: string): void
  patchExtensionPage(id: string, patch: ExtensionPagePatch): void
  rebindEditorBuffer(id: string, doc: DocumentRef, name: string): void
  setBrowserLocation(id: string, patch: { url?: string; title?: string; loading?: boolean }): void
  pinBuffer(id: string): void
  unpinBuffer(id: string): void
  promotePreview(id: string): void
  getBufferById(id: string): PaneContent | undefined
  reopenLastClosedBuffer(): void
  setPendingClose(pc: PendingClose | null): void
  confirmPendingClose(): void
}
