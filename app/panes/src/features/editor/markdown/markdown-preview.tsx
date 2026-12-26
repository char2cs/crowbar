import { usePreviewSource } from '@/features/editor/documents/model/use-preview-source'
import { MarkdownPreviewView } from '@/features/editor/markdown/markdown-preview-view'

export function MarkdownPreview({ bufferId }: { bufferId?: string }) {
  const { content, doc } = usePreviewSource(bufferId)
  return <MarkdownPreviewView doc={doc} content={content} scrollKey={bufferId ?? null} />
}
