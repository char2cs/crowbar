import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { CodeSyntaxPlugin } from '@platejs/code-block/react'
import { CodeSyntaxLeaf } from '@/components/ui/code-syntax-leaf'

it('wraps a highlighted token in a span carrying its token class', () => {
  const editor = createPlateEditor({
    plugins: [CodeSyntaxPlugin.withComponent(CodeSyntaxLeaf)],
    value: [
      {
        type: 'p',
        children: [{ text: 'func', code_syntax: true, className: 'hljs-keyword' }],
      },
    ],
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
