import { isSamePage } from '@/features/extension-page/extension-page-content'
import type { DocumentRef } from '@/lib/api/document/documents'
import { documentRefOf, sameDocument } from '@/features/editor/documents/document-ref'
import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'
import type { OpenEditorTabSpec } from '@/features/panes/types/editor/open-editor-tab-spec'

const MARKDOWN_PREVIEW = 'markdownPreview'
const HTML_PREVIEW = 'htmlPreview'

export const ownerOf = (ref: DocumentRef) => (ref.authority === 'workspace' ? ref.workspaceId : '')

export function specWorkspaceId(spec: OpenEditorTabSpec): string {
  switch (spec.type) {
    case 'editor':
      return ownerOf(spec.doc)
    case MARKDOWN_PREVIEW:
    case HTML_PREVIEW:
      return ownerOf(spec.source)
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
    case 'terminal':
      if (!spec.sessionId) return undefined
      return buffers.find((b) => b.type === 'terminal' && b.sessionId === spec.sessionId)
    case 'newTabPage':
      return findNewTabPage(buffers, paneTabIds)
    case 'extensionPage':
      return buffers.find((b) => b.type === 'extensionPage' && isSamePage(b, spec))
    default:
      return undefined
  }
}
