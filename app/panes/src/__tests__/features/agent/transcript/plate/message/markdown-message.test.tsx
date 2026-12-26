import { render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'

const mermaid = vi.hoisted(() => ({
  initialize: vi.fn(),
  render: vi.fn(async () => ({ svg: '<svg data-testid="mermaid-svg"></svg>' })),
}))
vi.mock('mermaid', () => ({ default: mermaid }))

describe('MarkdownMessage', () => {
  it('renders an answer that is only prose', () => {
    render(<MarkdownMessage>Here is what I found.</MarkdownMessage>)
    expect(screen.getByText('Here is what I found.')).toBeInTheDocument()
  })

  it('lets the reader select the streamed answer text', () => {
    render(<MarkdownMessage>Here is what I found.</MarkdownMessage>)
    expect(screen.getByText('Here is what I found.').closest('[data-selectable]')).not.toBeNull()
  })

  it('keeps a table an agent answered with', () => {
    render(<MarkdownMessage>{'| a | b |\n| --- | --- |\n| 1 | 2 |'}</MarkdownMessage>)
    expect(screen.getByText('1').closest('td')).not.toBeNull()
    expect(screen.getByText('a').closest('table')).not.toBeNull()
  })

  it('keeps a fenced code block and its contents', () => {
    render(<MarkdownMessage>{'```go\nfunc main() {}\n```'}</MarkdownMessage>)
    expect(screen.getByText(/func main/).closest('[data-slate-node="element"]')).not.toBeNull()
    expect(document.querySelector('pre')).not.toBeNull()
  })

  it('colours a streamed code block by its language once the grammar has loaded', async () => {
    const { rerender } = render(<MarkdownMessage>{'```python\ndef ma'}</MarkdownMessage>)
    rerender(<MarkdownMessage>{'```python\ndef main():\n    pass\n```\n\nDone.'}</MarkdownMessage>)
    await waitFor(
      () => expect(document.querySelector('pre .hljs-keyword')?.textContent).toBe('def'),
      { timeout: 10_000 },
    )
  }, 30_000)

  it('renders an inline code span inline, not as a block', () => {
    render(<MarkdownMessage>{'run `make dev` first'}</MarkdownMessage>)
    const code = screen.getByText('make dev')
    expect(code).toBeInTheDocument()
    expect(code.closest('pre')).toBeNull()
  })

  it('is read-only — a transcript is read, not edited', () => {
    render(<MarkdownMessage>plain</MarkdownMessage>)
    const editable = document.querySelector('[data-slate-editor]')
    expect(editable).not.toBeNull()
    expect(editable?.getAttribute('contenteditable')).toBe('false')
  })
})

describe('MarkdownMessage attachments', () => {
  it.each([
    ['a pasted text', '```text-attachment:AbC123xy\nsome long pasted text\n```'],
    ['a picture', '![shot](shot.png)'],
  ])('offers no way to reorder or delete %s in a reply', (_, markdown) => {
    render(<MarkdownMessage>{markdown}</MarkdownMessage>)

    expect(screen.queryByRole('button', { name: /reorder this attachment/i })).toBeNull()
    expect(screen.queryByRole('button', { name: /remove this attachment/i })).toBeNull()
  })
})

describe('MarkdownMessage streaming growth', () => {
  it('does not recreate the editor element across a streaming update', () => {
    const { rerender } = render(<MarkdownMessage>Building a</MarkdownMessage>)
    const before = document.querySelector('[data-slate-editor]')

    rerender(<MarkdownMessage>Building a CLI</MarkdownMessage>)

    expect(document.querySelector('[data-slate-editor]')).toBe(before)
  })

  it('keeps the same paragraph element while its text grows token by token', async () => {
    const { rerender, container } = render(<MarkdownMessage>Building</MarkdownMessage>)
    const paragraph = document.querySelector('[data-slate-node="element"]')

    rerender(<MarkdownMessage>Building a CLI</MarkdownMessage>)

    await waitFor(() => expect(container.textContent).toBe('Building a CLI'))
    expect(document.querySelector('[data-slate-node="element"]')).toBe(paragraph)
  })

  it('leaves an earlier, finished paragraph untouched when a new one starts', async () => {
    const { rerender } = render(<MarkdownMessage>{'First paragraph.'}</MarkdownMessage>)
    const firstElement = screen.getByText('First paragraph.')

    rerender(<MarkdownMessage>{'First paragraph.\n\nSecond'}</MarkdownMessage>)

    await waitFor(() => expect(screen.getByText('Second')).toBeInTheDocument())
    expect(screen.getByText('First paragraph.')).toBe(firstElement)
  })

  it('still renders correctly when growth is not a pure append (e.g. list markers resolve differently)', async () => {
    const { rerender } = render(<MarkdownMessage>{'- a'}</MarkdownMessage>)
    rerender(<MarkdownMessage>{'- a\n- b'}</MarkdownMessage>)

    await waitFor(() => expect(screen.getByText('b')).toBeInTheDocument())
    expect(screen.getByText('a')).toBeInTheDocument()
  })
})

describe('MarkdownMessage streaming fade-in', () => {
  it('splits a plain appended run into one fade-in span per word, and nothing else', async () => {
    const { rerender, container } = render(<MarkdownMessage>Building</MarkdownMessage>)
    rerender(<MarkdownMessage>Building a CLI</MarkdownMessage>)

    await waitFor(() => expect(container.textContent).toBe('Building a CLI'))
    const fresh = container.querySelectorAll('.chat-fresh-text')
    expect(Array.from(fresh).map((el) => el.textContent)).toEqual([' a ', 'CLI'])
    expect(screen.getByText('Building').closest('.chat-fresh-text')).toBeNull()
  })

  it('stages each word with increasing animation-delay', async () => {
    const clock = vi.spyOn(performance, 'now').mockReturnValue(1000)
    onTestFinished(() => clock.mockRestore())
    const { rerender, container } = render(<MarkdownMessage>{'one'}</MarkdownMessage>)
    rerender(<MarkdownMessage>{'one two three four'}</MarkdownMessage>)

    await waitFor(() => expect(container.textContent).toBe('one two three four'))
    const delays = Array.from(container.querySelectorAll('.chat-fresh-text')).map(
      (el) => (el as HTMLElement).style.animationDelay,
    )
    expect(delays).toEqual(['150ms', '180ms', '210ms'])
  })

  it.each([
    { name: 'a single-word new block in one span', next: 'First.\n\nSecond.', spans: ['Second.'] },
    {
      name: 'a multi-word new block across staggered spans',
      next: 'First.\n\nA whole new sentence.',
      spans: ['A ', 'whole ', 'new ', 'sentence.'],
    },
  ])('wraps $name (fallback path)', async ({ next, spans }) => {
    const { rerender, container } = render(<MarkdownMessage>{'First.'}</MarkdownMessage>)
    rerender(<MarkdownMessage>{next}</MarkdownMessage>)

    await waitFor(() => expect(container.textContent).toBe(next.replace('\n\n', '')))
    const fresh = Array.from(container.querySelectorAll('.chat-fresh-text'))
    expect(fresh.map((el) => el.textContent)).toEqual(spans)
    expect(screen.getByText('First.').closest('.chat-fresh-text')).toBeNull()
  })

  it('does not wrap text that was already there before streaming began', () => {
    render(<MarkdownMessage>Already here.</MarkdownMessage>)
    expect(document.querySelector('.chat-fresh-text')).toBeNull()
  })

  it('a later chunk gets its own independent fade spans, not a merge into the still-fading ones', async () => {
    const { rerender, container } = render(<MarkdownMessage>Hello</MarkdownMessage>)
    rerender(<MarkdownMessage>{'Hello there'}</MarkdownMessage>)
    await waitFor(() => expect(container.textContent).toBe('Hello there'))

    rerender(<MarkdownMessage>{'Hello there friend'}</MarkdownMessage>)
    await waitFor(() => expect(container.textContent).toBe('Hello there friend'))

    expect(container.querySelectorAll('.chat-fresh-text')).toHaveLength(2)
  })
})

describe('chat.stream.token perf span', () => {
  beforeEach(() => {
    delete window.__perfLog
    delete window.__measures
    performance.clearMarks()
    performance.clearMeasures()
    vi.stubGlobal('__CROWBAR_PERF__', true)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('records one measure per distinct text value, on mount and on update', async () => {
    const { rerender } = render(<MarkdownMessage>first</MarkdownMessage>)
    await waitFor(() => {
      expect(performance.getEntriesByName('chat.stream.token', 'measure')).toHaveLength(1)
    })

    rerender(<MarkdownMessage>first second</MarkdownMessage>)
    await waitFor(() => {
      expect(performance.getEntriesByName('chat.stream.token', 'measure')).toHaveLength(2)
    })
  })

  it('does not record a second measure when props are unchanged', async () => {
    const { rerender } = render(<MarkdownMessage>steady</MarkdownMessage>)
    await waitFor(() => {
      expect(performance.getEntriesByName('chat.stream.token', 'measure')).toHaveLength(1)
    })

    rerender(<MarkdownMessage>steady</MarkdownMessage>)
    await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
    expect(performance.getEntriesByName('chat.stream.token', 'measure')).toHaveLength(1)
  })
})

describe('MarkdownMessage fade-in', () => {
  it('wraps each newly-streamed word in its own animated span, staggered', async () => {
    const { rerender } = render(<MarkdownMessage>Building</MarkdownMessage>)
    rerender(<MarkdownMessage>Building a CLI now</MarkdownMessage>)

    await waitFor(() => {
      expect(document.querySelectorAll('.chat-fresh-text').length).toBeGreaterThan(0)
    })
    const spans = [...document.querySelectorAll<HTMLElement>('.chat-fresh-text')]
    expect(spans.map((s) => s.textContent).join('')).toBe(' a CLI now')
    const delays = spans.map((s) => s.style.animationDelay)
    expect(delays.length).toBe(3)
    expect(new Set(delays).size).toBe(3)
    expect(delays.every((d) => d.endsWith('ms'))).toBe(true)
  })

  it('leaves already-settled text unanimated', async () => {
    const { rerender } = render(<MarkdownMessage>Building</MarkdownMessage>)
    rerender(<MarkdownMessage>Building a CLI</MarkdownMessage>)
    await waitFor(() => {
      expect(document.querySelectorAll('.chat-fresh-text').length).toBeGreaterThan(0)
    })
    const animated = [...document.querySelectorAll('.chat-fresh-text')]
      .map((s) => s.textContent)
      .join('')
    expect(animated).not.toContain('Building')
  })
})

function Draft() {
  const editor = usePlateEditor({
    plugins: chatComposerPlugins,
    value: chatMarkdownToValue('```mermaid\ngraph TD\n```'),
  })
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

describe('MarkdownMessage diagram fences', () => {
  beforeEach(() => mermaid.render.mockClear())
  const state = () => document.querySelector<HTMLElement>('.chat-diagram-block')?.dataset.state

  it('shows a skeleton while a mermaid fence is open and renders the diagram once when it closes', async () => {
    const steps = [
      'Here:\n\n`',
      'Here:\n\n``',
      'Here:\n\n```merm',
      'Here:\n\n```mermaid\ngraph TD\n',
      'Here:\n\n```mermaid\ngraph TD\nA-->B\n',
    ]
    const { rerender } = render(<MarkdownMessage>{steps[0]!}</MarkdownMessage>)
    for (const text of steps.slice(2)) {
      rerender(<MarkdownMessage>{text}</MarkdownMessage>)
      await waitFor(() => expect(state()).toBe('skeleton'))
    }
    expect(screen.queryByText(/A-->B/)?.closest('.hidden')).not.toBeNull()
    rerender(<MarkdownMessage>{'Here:\n\n```mermaid\ngraph TD\nA-->B\n```\n'}</MarkdownMessage>)
    expect(mermaid.render).not.toHaveBeenCalled()
    await waitFor(() => expect(state()).toBe('diagram'), { timeout: 3000 })
    expect(mermaid.render).toHaveBeenCalledTimes(1)
  })

  it('renders a mermaid fence in a composer draft as code, as today', () => {
    render(<Draft />)
    expect(document.querySelector('.chat-diagram-block')).toBeNull()
    expect(document.querySelector('pre')?.textContent).toContain('graph TD')
  })

  it('shows an open fence of a retired drawing language as plain code, not a skeleton', () => {
    render(<MarkdownMessage>{'```sketch\n{"elements":['}</MarkdownMessage>)
    expect(document.querySelector('.chat-diagram-block')).toBeNull()
    expect(document.querySelector('pre')?.textContent).toContain('elements')
  })

  it('falls back to plain code when the stream ends inside the fence', async () => {
    const text = 'Here:\n\n```mermaid\ngraph TD\n'
    const { rerender } = render(<MarkdownMessage>{'Here:'}</MarkdownMessage>)
    rerender(<MarkdownMessage>{text}</MarkdownMessage>)
    await waitFor(() => expect(state()).toBe('skeleton'))
    rerender(<MarkdownMessage settled>{text}</MarkdownMessage>)
    expect(state()).toBe('code')
    expect(document.querySelector('[data-slot="skeleton"]')).toBeNull()
    expect(mermaid.render).not.toHaveBeenCalled()
  })
})
