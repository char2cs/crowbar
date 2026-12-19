import { useMemo } from 'react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
<<<<<<< HEAD:app/panes/src/__tests__/features/editor/markdown/plate/asset/html-node.test.tsx
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { markdownPlugins } from '@/features/editor/markdown/plate/rule/markdown-plugins'
import { parseMarkdown } from '@/features/editor/markdown/plate/source/markdown-serialization'
=======
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { markdownPlugins } from '@/features/editor/markdown/plate/rule/markdown-plugins'
import { parseMarkdown } from '@/features/editor/markdown/plate/source/markdown-serialization'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/editor/markdown/plate/html-node.test.tsx

const HOSTILE_HTML = `<div>
<img src=x onerror="document.body.dataset.xss=1">
<script>document.body.dataset.xss=1</script>
<a href="javascript:document.body.dataset.xss=1">x</a>
<b>kept</b>
</div>
`

const xssFlag = () => document.body.dataset.xss

function MarkdownDocument({ markdown }: { markdown: string }) {
  const value = useMemo(() => parseMarkdown(markdown).value, [markdown])
  const editor = usePlateEditor({ plugins: markdownPlugins, value })
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

beforeEach(() => {
  delete document.body.dataset.xss
})

async function renderBlock() {
  const { container } = render(<MarkdownDocument markdown={HOSTILE_HTML} />)
  await screen.findByText('kept')
  const block = container.querySelector('.markdown-html-block')
  if (!block) throw new Error('raw HTML block did not render')
  return block
}

describe('HtmlElement (raw HTML block in a markdown file)', () => {
  it('renders no script element', async () => {
    const block = await renderBlock()

    expect(block.querySelector('script')).toBeNull()
    expect(xssFlag()).toBeUndefined()
  })

  it('renders no event-handler attribute', async () => {
    const block = await renderBlock()

    const handlers = Array.from(block.querySelectorAll('*')).flatMap((el) =>
      el.getAttributeNames().filter((name) => name.startsWith('on')),
    )
    expect(handlers).toEqual([])
    expect(block.querySelector('[onerror]')).toBeNull()
    expect(xssFlag()).toBeUndefined()
  })

  it('renders no javascript: link', async () => {
    const block = await renderBlock()

    expect(block.querySelector('a[href^="javascript:" i]')).toBeNull()
    expect(xssFlag()).toBeUndefined()
  })

  it('keeps the harmless markup', async () => {
    const block = await renderBlock()

    const kept = block.querySelector('b')
    expect(kept?.textContent).toBe('kept')
  })
})

afterEach(cleanup)

function htmlBlock(html: string): Element {
  const { container } = render(<MarkdownMessageStatic>{html}</MarkdownMessageStatic>)
  const block = container.querySelector('.markdown-html-block')
  if (!block) throw new Error('no raw HTML block rendered')
  return block
}

describe('a raw HTML block', () => {
  it('keeps a README header as written', () => {
    const block = htmlBlock(
      [
        '<div align="center">',
        '<img src="https://example.com/logo.png" alt="Logo" width="120">',
        '<h1>Title</h1>',
        '<a href="https://tauri.app/">Tauri</a>',
        '<details><summary>More</summary>Body</details>',
        '</div>',
      ].join('\n'),
    )
    expect(block.querySelector('div[align="center"] img[width="120"]')).not.toBeNull()
    expect(block.querySelector('h1')?.textContent).toBe('Title')
    expect(block.querySelector('a[href="https://tauri.app/"]')).not.toBeNull()
    expect(block.querySelector('details summary')).not.toBeNull()
  })

  it.each([
    ['a <style> sheet', '<div>x</div><style>*{display:none}</style>', 'style'],
    ['a style attribute', '<div style="position:fixed;inset:0;z-index:9999">x</div>', '[style]'],
    ['an app class', '<div class="fixed inset-0 z-50">x</div>', '[class]'],
    [
      'a form',
      '<form action="https://evil.example/"><input name="code"><button>Pair</button></form>',
      'form, input, button',
    ],
    [
      'a textarea or select',
      '<div><textarea></textarea><select><option>a</option></select></div>',
      'textarea, select',
    ],
    [
      'an image-map area',
      '<div><img usemap="#m"><map name="m"><area href="https://evil.example/" shape="rect"></map></div>',
      'map, area',
    ],
    [
      'inline SVG',
      '<div><svg><a href="https://evil.example/"><text>x</text></a></svg></div>',
      'svg, a',
    ],
  ])('drops %s', (_label, html, selector) => {
    expect(htmlBlock(html).querySelector(selector)).toBeNull()
  })
})
