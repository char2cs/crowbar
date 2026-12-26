import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'

export function ComposedMarkdown({ children }: { children: string }) {
  const editor = usePlateEditor(
    { plugins: chatComposerPlugins, value: chatMarkdownToValue(children) },
    [],
  )
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}
