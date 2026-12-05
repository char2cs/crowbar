import { cleanup, render } from '@testing-library/react'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { afterEach, describe, expect, it } from 'vitest'

import { markdownPlugins } from '@/features/editor/markdown/plate/markdown-plugins'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/plate/markdown-serialization'

afterEach(cleanup)

function draw(markdown: string) {
  const editor = createPlateEditor({
    plugins: markdownPlugins,
    value: parseMarkdown(markdown).value,
  })
  const { container } = render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  return { editor, container }
}

const ligatures = (root: HTMLElement) =>
  [...root.querySelectorAll('[data-typographic-ligature]')].map((el) => el.textContent)

describe('the markdown document shows typographic ligatures', () => {
  it.each([
    ['prose', 'Step one -> step two... done (c)', ['->', '...', '(c)']],
    ['a heading', '# Before <=> after', ['<=>']],
    ['a table cell', '| a | b |\n| --- | --- |\n| x != y | 1 |', ['!=']],
    ['inline code', 'run `a -> b` now', []],
    ['a fenced code block', '```ts\nconst f = (a) => a >= 1\n```', []],
    ['inline maths', 'where $a <= b$ holds', []],
    ['a link', '[a -> b](https://example.com/a->b)', []],
  ])('in %s', (_label, markdown, expected) => {
    expect(ligatures(draw(markdown).container)).toEqual(expected)
  })

  it('leaves the document, its text and what it saves exactly as typed', () => {
    const markdown = 'a -> b <=> c --> d ==> e |-> f != g >= h <= i +- j... (c) (tm)\n'
    const { editor, container } = draw(markdown)
    expect(ligatures(container)).toHaveLength(12)
    expect(editor.api.string([])).toBe(markdown.trim())
    expect(container.textContent).toContain(markdown.trim())
    expect(plateValueToMarkdown(editor.children)).toBe(markdown)
  })
})
