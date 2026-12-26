import { render } from '@testing-library/react'
import { expect, it } from 'vitest'
import { BaseCodeSyntaxPlugin } from '@platejs/code-block'
import { createStaticEditor, PlateStatic } from 'platejs/static'
import { CodeSyntaxLeafStatic } from '@/components/ui/code-leaf/code-syntax-leaf-static'

const DOC = [
  { type: 'p', children: [{ text: 'func', code_syntax: true, className: 'hljs-keyword' }] },
]

it('wraps a highlighted token in a span carrying its token class', () => {
  const editor = createStaticEditor({
    plugins: [BaseCodeSyntaxPlugin.withComponent(CodeSyntaxLeafStatic)],
    value: DOC,
  })
  const { getByText } = render(<PlateStatic editor={editor} />)

  expect(getByText('func').parentElement).toHaveAttribute(
    'class',
    expect.stringContaining('hljs-keyword'),
  )
})
