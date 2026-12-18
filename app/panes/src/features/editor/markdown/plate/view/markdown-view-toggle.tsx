import { documentRefOf } from '@/features/editor/documents/registry/document-ref'
import { documentText } from '@/features/editor/documents/model/document-text'
import { findEditorBuffer } from '@/features/editor/lib/buffer/buffer-save'
import { MarkdownViewButton } from '@/features/editor/markdown/plate/view/markdown-view-button'
import { useMarkdownViewStore, selectMarkdownView } from './markdown-view-store'

export function MarkdownViewToggle({ bufferId }: { bufferId: string }) {
  const view = useMarkdownViewStore(selectMarkdownView(bufferId))
  const toggleView = useMarkdownViewStore((s) => s.toggleView)

  const onClick = () => {
    const buffer = findEditorBuffer(bufferId)
    if (buffer) documentText(documentRefOf(buffer))
    toggleView(bufferId)
  }

  return <MarkdownViewButton view={view} onClick={onClick} />
}
