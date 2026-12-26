import { render } from '@testing-library/react'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'

const cell = (type: 'td' | 'th', text: string) => ({
  type,
  children: [{ type: 'p', children: [{ text }] }],
})

export const COMMENT_TABLE = [
  {
    type: 'table',
    children: [
      { type: 'tr', children: [cell('th', 'head'), cell('th', 'head 2')] },
      { type: 'tr', children: [cell('td', 'one'), cell('td', 'two')] },
    ],
  },
]

export const COMMENT_CODE = [
  {
    type: 'code_block',
    lang: 'ts',
    children: [{ type: 'code_line', children: [{ text: 'const a = 1' }] }],
  },
]

export function renderCommentValue(value: unknown[]): HTMLElement {
  const editor = createPlateEditor({ plugins: chatComposerPlugins, value: value as never })
  return render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  ).container
}
