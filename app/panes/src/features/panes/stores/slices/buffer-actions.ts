import type { BranchReviewView } from '@/features/panes/types/branch-review-view'
import type { OpenEditorTabSpec } from '@/features/panes/types/open-editor-tab-spec'
import type { PaneContent } from '@/features/panes/types/pane-content'
import type { PendingClose } from '@/features/panes/types/pending-close'
import type { DocumentRef } from '@/lib/api/documents'

export interface BufferActions {
  openContent(spec: OpenEditorTabSpec, opts?: { paneId?: string; replaceTabId?: string }): string
  closeBuffer(id: string): void
  renameBuffer(id: string, name: string): void
  rebindEditorBuffer(id: string, doc: DocumentRef, name: string): void
  setBranchReviewView(id: string, view: BranchReviewView): void
  setBrowserLocation(id: string, patch: { url?: string; title?: string; loading?: boolean }): void
  pinBuffer(id: string): void
  unpinBuffer(id: string): void
  promotePreview(id: string): void
  getBufferById(id: string): PaneContent | undefined
  reopenLastClosedBuffer(): void
  setPendingClose(pc: PendingClose | null): void
  confirmPendingClose(): void
}
