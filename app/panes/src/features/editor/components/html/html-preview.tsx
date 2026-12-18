import { usePreviewSource } from '@/features/editor/documents/model/use-preview-source'
import { HtmlPreviewView } from '@/features/editor/components/html/html-preview-view'

export function HtmlPreview({ bufferId }: { bufferId?: string }) {
  const { shown, doc, content } = usePreviewSource(bufferId)
  if (!shown) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        No active buffer
      </div>
    )
  }
  return <HtmlPreviewView doc={doc} content={content} />
}
