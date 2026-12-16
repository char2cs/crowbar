import type { DocumentRef } from '@/lib/api/documents'
import { documentRefOf, sameDocument } from '@/features/editor/documents/document-ref'
import { isEditorContent, type PaneContent } from '@/features/panes/types/pane-content'
import type { OpenEditorTabSpec } from '@/features/panes/types/open-editor-tab-spec'

const MARKDOWN_PREVIEW = 'markdownPreview'
const HTML_PREVIEW = 'htmlPreview'
const BRANCH_REVIEW = 'branchReview'

export const ownerOf = (ref: DocumentRef) => (ref.authority === 'workspace' ? ref.workspaceId : '')

export function specWorkspaceId(spec: OpenEditorTabSpec): string {
  switch (spec.type) {
    case 'editor':
      return ownerOf(spec.doc)
    case MARKDOWN_PREVIEW:
    case HTML_PREVIEW:
      return ownerOf(spec.source)
    case BRANCH_REVIEW:
      return spec.wsId
    default:
      return spec.workspaceId
  }
}

function findPreview(
  buffers: readonly PaneContent[],
  spec: Extract<OpenEditorTabSpec, { source: DocumentRef }>,
): PaneContent | undefined {
  return buffers.find(
    (b) =>
      (b.type === MARKDOWN_PREVIEW || b.type === HTML_PREVIEW) &&
      b.type === spec.type &&
      sameDocument(b.source, spec.source),
  )
}

function findNewTabPage(
  buffers: readonly PaneContent[],
  paneTabIds: readonly string[],
): PaneContent | undefined {
  const inPane = new Set(paneTabIds)
  return buffers.find((b) => b.type === 'newTabPage' && inPane.has(b.id))
}

export function findOpenBuffer(
  buffers: readonly PaneContent[],
  spec: OpenEditorTabSpec,
  paneTabIds: readonly string[],
): PaneContent | undefined {
  switch (spec.type) {
    case 'editor':
      return buffers.find((b) => isEditorContent(b) && sameDocument(documentRefOf(b), spec.doc))
    case MARKDOWN_PREVIEW:
    case HTML_PREVIEW:
      return findPreview(buffers, spec)
    case BRANCH_REVIEW:
      return buffers.find((b) => b.type === BRANCH_REVIEW && b.wsId === spec.wsId)
    case 'terminal':
      if (!spec.sessionId) return undefined
      return buffers.find((b) => b.type === 'terminal' && b.sessionId === spec.sessionId)
    case 'newTabPage':
      return findNewTabPage(buffers, paneTabIds)
    default:
      return undefined
  }
}
