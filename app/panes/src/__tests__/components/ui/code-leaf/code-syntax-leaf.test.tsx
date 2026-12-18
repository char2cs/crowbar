import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { CodeSyntaxPlugin } from '@platejs/code-block/react'
import { CodeSyntaxLeaf } from '@/components/ui/code-leaf/code-syntax-leaf'

const DOC = [
  { type: 'p', children: [{ text: 'func', code_syntax: true, className: 'hljs-keyword' }] },
]

it('wraps a highlighted token in a span carrying its token class', () => {
  const editor = createPlateEditor({
    plugins: [CodeSyntaxPlugin.withComponent(CodeSyntaxLeaf)],
    value: DOC,
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )

  expect(screen.getByText('func').parentElement).toHaveAttribute(
    'class',
    expect.stringContaining('hljs-keyword'),
  )
})
