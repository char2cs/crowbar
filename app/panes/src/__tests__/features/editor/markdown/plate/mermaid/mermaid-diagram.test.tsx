import { afterEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import { MermaidDiagram } from '@/features/editor/markdown/plate/mermaid/mermaid-diagram'
import type { MermaidRenderState } from '@/features/editor/markdown/plate/mermaid/mermaid-render-state'

const INVALID_FLOWCHART = 'graph TD\n  A-->'
const VALID_FLOWCHART = 'graph TD\n  A-->B'
const SLOW = { timeout: 20_000 }

await import('mermaid')

function stubGetBBox(impl: () => unknown) {
  Object.defineProperty(SVGElement.prototype, 'getBBox', { value: impl, configurable: true })
}

function newBodyChildren(before: Set<Element>) {
  return Array.from(document.body.children).filter((node) => !before.has(node))
}

function renderDiagram(code: string) {
  let settle: (state: MermaidRenderState) => void = () => {}
  const settled = new Promise<MermaidRenderState>((resolve) => (settle = resolve))
  const onStateChange = vi.fn((state: MermaidRenderState) => {
    if (state !== 'pending') settle(state)
  })
  const view = render(<MermaidDiagram code={code} onStateChange={onStateChange} />)
  const before = new Set(Array.from(document.body.children))
  return { ...view, before, onStateChange, settle: () => act(() => settled) }
}

describe('MermaidDiagram', () => {
  afterEach(() => {
    Reflect.deleteProperty(SVGElement.prototype, 'getBBox')
  })

  it.each([
    ['the source is invalid', INVALID_FLOWCHART, () => {}, /couldn't render this diagram/i],
    [
      'valid source fails during layout',
      VALID_FLOWCHART,
      () =>
        stubGetBBox(() => {
          throw new Error('layout failed')
        }),
      /layout failed/i,
    ],
  ])(
    'shows the in-pane error and leaves nothing in document.body when %s',
    SLOW,
    async (_label, code, prepare, message) => {
      prepare()
      const { before, onStateChange, settle } = renderDiagram(code)

      expect(await settle()).toBe('error')

      expect(screen.getByText(message)).toBeInTheDocument()
      expect(onStateChange).toHaveBeenLastCalledWith('error')
      expect(newBodyChildren(before)).toEqual([])
      expect(document.body.textContent).not.toContain('Syntax error in text')
    },
  )

  it('renders a valid diagram into its pane', SLOW, async () => {
    stubGetBBox(() => ({ x: 0, y: 0, width: 40, height: 20 }))
    const { container, before, onStateChange, settle } = renderDiagram(VALID_FLOWCHART)

    expect(await settle()).toBe('success')

    expect(onStateChange).toHaveBeenLastCalledWith('success')
    expect(container.querySelector('.mermaid-diagram svg')).not.toBeNull()
    expect(newBodyChildren(before)).toEqual([])
  })
})
