import { useCallback, useMemo } from 'react'
import type { DocumentRef } from '@/lib/api/document/documents'
import { documentRefOf, documentUri, refFromUri } from '@/features/editor/documents/document-ref'
import {
  documentText,
  onExternalText,
  registerPendingWriter,
  replaceDocumentText,
} from '@/features/editor/documents/model/document-text'
import { useReadOnlyReason } from '@/features/editor/hooks/appearance/use-read-only-reason'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { useBufferById } from '@/features/workspace/stores/hooks/use-buffer-store'
import type { MarkdownAssetInfo } from '../asset/markdown-asset-info'
import type { RichMarkdownDocument } from '../source/rich-markdown-document'

const HOST_AUTHORITY = 'host'
const noop = () => {}

type Bindings = Omit<RichMarkdownDocument, 'content'>

export function useRichEditorBindings(bufferId: string, doc: DocumentRef | null): Bindings {
  const buffer = useBufferById(bufferId)
  const editor = buffer && isEditorContent(buffer) ? buffer : null
  const readOnly = useReadOnlyReason(editor?.workspaceId) !== null
  const assetUri = editor && !editor.isVirtual ? documentUri(documentRefOf(editor)) : null
  const asset = useMemo(() => assetOf(assetUri), [assetUri])
  const isHostFile = editor?.authority === HOST_AUTHORITY
  const linkWorkspace = buffer && !isHostFile ? buffer.workspaceId : null
  const write = useMemo(
    () => (doc ? (text: string) => replaceDocumentText(doc, text) : null),
    [doc],
  )
  const holdPending = useCallback(
    (flush: () => void) => (doc ? registerPendingWriter(doc, flush) : noop),
    [doc],
  )
  const followExternal = useCallback(
    (adopt: (text: string) => void) => (doc ? followDocument(doc, adopt) : noop),
    [doc],
  )
  return { scrollKey: bufferId, write, holdPending, followExternal, asset, linkWorkspace, readOnly }
}

function assetOf(uri: string | null): MarkdownAssetInfo | null {
  const ref = uri ? refFromUri(uri) : null
  return ref ? { doc: ref } : null
}

function followDocument(doc: DocumentRef, adopt: (text: string) => void): () => void {
  return onExternalText(doc, () => {
    const text = documentText(doc)
    if (text !== null) adopt(text)
  })
}
