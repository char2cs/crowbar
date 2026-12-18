import { useEffect, useRef, useState } from 'react'
import { readDocument, type DocumentRef } from '@/lib/api/document/documents'
import { HOST_AUTHORITY, siblingRef } from '@/features/editor/documents/registry/document-ref'
import { mimeForPath, toDataUrl } from '@/features/editor/lib/buffer/asset-data-url'
import { buildHostPreviewDocument, buildHtmlPreviewDocument } from './html-preview-document'

const WORKSPACE_SANDBOX = 'allow-scripts allow-forms allow-popups allow-modals'
const HOST_SANDBOX = ''

function readText(ref: DocumentRef): Promise<string> {
  return readDocument(ref).then((read) => read.text)
}

async function loadAssetFor(doc: DocumentRef | null, reference: string): Promise<string | null> {
  const ref = doc ? siblingRef(doc, reference) : null
  const mime = ref ? mimeForPath(ref.path) : null
  if (!ref || !mime) return null
  return toDataUrl(mime, await readText(ref))
}

function buildPreview(content: string, doc: DocumentRef | null): Promise<string> {
  if (doc?.authority === HOST_AUTHORITY) return buildHostPreviewDocument(content, doc, readText)
  return buildHtmlPreviewDocument(content, (reference) => loadAssetFor(doc, reference))
}

function followPreview(
  content: string,
  doc: DocumentRef | null,
  onBuilt: (html: string) => void,
): () => void {
  let cancelled = false
  void buildPreview(content, doc).then((html) => {
    if (!cancelled) onBuilt(html)
  })
  return () => {
    cancelled = true
  }
}

export function HtmlPreviewView({ doc, content }: { doc: DocumentRef | null; content: string }) {
  const [iframeContent, setIframeContent] = useState('')
  const containerRef = useRef<HTMLDivElement>(null)

  useEffect(() => followPreview(content, doc, setIframeContent), [content, doc])

  return (
    <div ref={containerRef} className="html-preview h-full w-full bg-white">
      <iframe
        title="HTML Preview"
        srcDoc={iframeContent}
        className="h-full w-full border-none"
        sandbox={doc?.authority === HOST_AUTHORITY ? HOST_SANDBOX : WORKSPACE_SANDBOX}
      />
    </div>
  )
}
