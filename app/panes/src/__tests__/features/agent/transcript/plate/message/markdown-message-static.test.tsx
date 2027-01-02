import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import * as serialization from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { chatStore } from '@/features/agent/stores/chat-store'
import { drawTranscript } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { measureRows } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'

function renderInteractive(text: string) {
  return render(<MarkdownMessage>{text}</MarkdownMessage>)
}

const RENDERS: [string, string, () => void][] = [
  [
    'an answer that is only prose',
    'Here is what I found.',
    () => expect(screen.getByText('Here is what I found.')).toBeInTheDocument(),
  ],
  [
    'an answer the reader can select',
    'Here is what I found.',
    () =>
      expect(screen.getByText('Here is what I found.').closest('[data-selectable]')).not.toBeNull(),
  ],
  [
    'a table an agent answered with',
    '| a | b |\n| --- | --- |\n| 1 | 2 |',
    () => {
      expect(screen.getByText('1').closest('td')).not.toBeNull()
      expect(screen.getByText('a').closest('table')).not.toBeNull()
    },
  ],
  [
    'a fenced code block and its contents',
    '```go\nfunc main() {}\n```',
    () => {
      expect(document.querySelector('pre')).not.toBeNull()
      expect(document.querySelector('pre')?.textContent).toContain('func main')
    },
  ],
  [
    'an inline code span inline, not as a block',
    'run `make dev` first',
    () => {
      const code = screen.getByText('make dev')
      expect(code).toBeInTheDocument()
      expect(code.closest('pre')).toBeNull()
    },
  ],
  [
    'a link, href and text',
    '[the site](https://example.com)',
    () => {
      const anchor = screen.getByText('the site').closest('a')
      expect(anchor).not.toBeNull()
      expect(anchor?.getAttribute('href')).toContain('example.com')
    },
  ],
  [
    'a callout with its marker stripped, not shown as `[!NOTE]`',
    '> [!NOTE]\n> Careful with this one.',
    () => {
      expect(screen.getByText('Careful with this one.')).toBeInTheDocument()
      expect(screen.queryByText(/\[!NOTE\]/)).toBeNull()
    },
  ],
  [
    'an image',
    '![an image](https://example.com/pic.png)',
    () => {
      const img = document.querySelector('img')
      expect(img).not.toBeNull()
      expect(img?.getAttribute('src')).toContain('pic.png')
      expect(img?.getAttribute('alt')).toBe('an image')
    },
  ],
  [
    'a raw HTML block, tags and all, not as escaped text',
    '<div align="center"><strong>Raw block</strong></div>',
    () => {
      expect(document.querySelector('div.markdown-html-block strong')).not.toBeNull()
      expect(screen.getByText('Raw block')).toBeInTheDocument()
    },
  ],
  [
    'a horizontal rule',
    'above\n\n---\n\nbelow',
    () => expect(screen.getByRole('separator')).toBeInTheDocument(),
  ],
  [
    'a task list with its boxes',
    '- [x] done\n- [ ] still open',
    () => {
      expect(screen.getByText('still open')).toBeInTheDocument()
      const boxes = screen.getAllByRole('checkbox')
      expect(boxes.map((box) => box.getAttribute('aria-checked'))).toEqual(['true', 'false'])
    },
  ],
  [
    'no drag handle for a settled attachment — text-attachment fence or file-card link',
    '```text-attachment:AbC123xy\nsome long pasted text\n```',
    () => expect(screen.queryByRole('button', { name: /reorder this attachment/i })).toBeNull(),
  ],
]

describe('MarkdownMessageStatic', () => {
  it.each(RENDERS)('renders %s', (_, markdown, check) => {
    render(<MarkdownMessageStatic>{markdown}</MarkdownMessageStatic>)
    expect(check).not.toThrow()
  })

  it('colours a fenced code block by its language once the grammar has loaded', async () => {
    render(<MarkdownMessageStatic>{'```go\nfunc main() {}\n```'}</MarkdownMessageStatic>)
    await vi.waitFor(
      () => expect(document.querySelector('pre .hljs-keyword')?.textContent).toBe('func'),
      { timeout: 10_000 },
    )
  }, 30_000)

  it('is not editable — a settled message is read, never typed into', () => {
    render(<MarkdownMessageStatic>plain</MarkdownMessageStatic>)
    const root = document.querySelector('[data-slate-editor]')
    expect(root).not.toBeNull()
    expect(root?.hasAttribute('contenteditable')).toBe(false)
  })
})

const FULL_FIXTURE = [
  '# Heading One',
  '',
  '## Heading Two',
  '',
  'A paragraph with **bold**, *italic*, and `inline code`, plus a [link](https://example.com/page).',
  '',
  '- Item one',
  '- Item two',
  '',
  '1. First',
  '2. Second',
  '',
  '| Column A | Column B |',
  '| --- | --- |',
  '| 1 | 2 |',
  '',
  '```go',
  'func main() {',
  '\tfmt.Println("hi")',
  '}',
  '```',
  '',
  '![An image](https://example.com/image.png)',
  '',
  '> [!NOTE]',
  '> Something worth calling out.',
  '',
  '<div align="center"><strong>Raw HTML block</strong></div>',
].join('\n')

const NODE_SELECTOR = '[data-slate-node="element"]'

describe('MarkdownMessageStatic vs. MarkdownMessage parity', () => {
  it('renders the same text content for the full fixture', () => {
    const interactive = renderInteractive(FULL_FIXTURE)
    const staticRender = render(<MarkdownMessageStatic>{FULL_FIXTURE}</MarkdownMessageStatic>)

    expect(staticRender.container.textContent).toBe(interactive.container.textContent)
  })

  it('renders the same element tag sequence for the full fixture', () => {
    const interactive = renderInteractive(FULL_FIXTURE)
    const staticRender = render(<MarkdownMessageStatic>{FULL_FIXTURE}</MarkdownMessageStatic>)

    const interactiveTags = Array.from(interactive.container.querySelectorAll(NODE_SELECTOR)).map(
      (el) => el.tagName,
    )
    const staticTags = Array.from(staticRender.container.querySelectorAll(NODE_SELECTOR)).map(
      (el) => el.tagName,
    )

    expect(staticTags).toEqual(interactiveTags)
    expect(staticTags.length).toBeGreaterThan(20)
    expect(staticTags).toEqual(expect.arrayContaining(['H1', 'H2', 'A', 'TABLE', 'TR', 'TH', 'TD']))
  })

  it('renders both list flavors: an unordered item (role=listitem) and an ordered <ol><li>, same as the interactive editor', () => {
    const interactive = renderInteractive(FULL_FIXTURE)
    const staticRender = render(<MarkdownMessageStatic>{FULL_FIXTURE}</MarkdownMessageStatic>)

    const staticListItems = staticRender.container.querySelectorAll('[role="listitem"]')
    const interactiveListItems = interactive.container.querySelectorAll('[role="listitem"]')
    expect(staticListItems).toHaveLength(interactiveListItems.length)
    expect(staticListItems).toHaveLength(2)

    const staticOl = staticRender.container.querySelectorAll('ol > li')
    const interactiveOl = interactive.container.querySelectorAll('ol > li')
    expect(staticOl).toHaveLength(interactiveOl.length)
    expect(staticOl).toHaveLength(2)
  })

  it('renders the same href and image src for the full fixture', () => {
    const interactive = renderInteractive(FULL_FIXTURE)
    const staticRender = render(<MarkdownMessageStatic>{FULL_FIXTURE}</MarkdownMessageStatic>)

    expect(staticRender.container.querySelector('a')?.getAttribute('href')).toBe(
      interactive.container.querySelector('a')?.getAttribute('href'),
    )
    expect(staticRender.container.querySelector('img')?.getAttribute('src')).toBe(
      interactive.container.querySelector('img')?.getAttribute('src'),
    )
  })

  it('breaks a chat message’s line where the interactive editor does', () => {
    const text = 'one\ntwo\nthree'
    const interactive = renderInteractive(text)
    const staticRender = render(
      <MarkdownMessageStatic variant="chat">{text}</MarkdownMessageStatic>,
    )
    const whiteSpace = (root: HTMLElement) =>
      getComputedStyle(root.querySelector('.agent-prose')!).whiteSpace

    expect(staticRender.container.textContent).toBe(interactive.container.textContent)
    expect(whiteSpace(interactive.container)).toBe('pre-wrap')
    expect(whiteSpace(staticRender.container)).toBe(whiteSpace(interactive.container))
  })

  it('renders the callout and raw HTML block identically', () => {
    const interactive = renderInteractive(FULL_FIXTURE)
    const staticRender = render(<MarkdownMessageStatic>{FULL_FIXTURE}</MarkdownMessageStatic>)

    expect(
      staticRender.container.querySelector('[data-slate-node="element"] .markdown-html-block')
        ?.innerHTML,
    ).toBe(
      interactive.container.querySelector('[data-slate-node="element"] .markdown-html-block')
        ?.innerHTML,
    )
    expect(staticRender.container.textContent).toContain('Something worth calling out.')
    expect(staticRender.container.textContent).not.toMatch(/\[!NOTE\]/)
  })
})

describe('a settled message in a transcript', () => {
  it('is parsed once however often it is mounted there', () => {
    chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} })
    const l = ledger()
    seedFeed('chat-1', [l.prompt('r1', 'say it again'), l.prompt('r2', 'say it again')])
    const parse = vi.spyOn(serialization, 'chatMarkdownToReading')
    const restoreLayout = measureRows({ row: 100, viewport: 800 })

    drawTranscript()

    expect(screen.getAllByText('say it again')).toHaveLength(2)
    expect(parse.mock.calls.filter(([md]) => md === 'say it again')).toHaveLength(1)
    parse.mockRestore()
    restoreLayout()
  })
})
