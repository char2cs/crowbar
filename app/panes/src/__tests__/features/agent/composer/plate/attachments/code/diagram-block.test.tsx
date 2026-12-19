import { act, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/plate/attachments/diagram-block.test.tsx
import type { MermaidRenderState } from '@/features/editor/markdown/plate/mermaid/mermaid-render-state'
import { DiagramBlock } from '@/features/agent/composer/plate/attachments/code/diagram-block'
=======
import type { MermaidRenderState } from '@/features/editor/markdown/plate/mermaid/mermaid-render-state'
import { DiagramBlock } from '@/features/agent/composer/plate/attachments/code/diagram-block'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/plate/attachments/code/diagram-block.test.tsx

let report: ((state: MermaidRenderState) => void) | undefined
vi.mock('@/features/editor/markdown/plate/mermaid/mermaid-diagram', () => ({
  MermaidDiagram: ({ onStateChange }: { onStateChange: (s: MermaidRenderState) => void }) => {
    report = onStateChange
    return <svg data-testid="mermaid-svg" />
  },
}))

const animate = vi.fn()
const code = <pre>graph TD</pre>

function block() {
  return document.querySelector<HTMLElement>('.chat-diagram-block')!
}

beforeEach(() => {
  report = undefined
  animate.mockClear()
  Object.defineProperty(HTMLElement.prototype, 'animate', { value: animate, configurable: true })
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
    height: 300,
  } as DOMRect)
})

afterEach(() => {
  vi.restoreAllMocks()
  delete (HTMLElement.prototype as { animate?: unknown }).animate
})

const GROWN = [{ height: '160px' }, { height: '300px' }]

describe('DiagramBlock', () => {
  it.each([
    { name: 'animates its height', reduced: false, animations: 1 },
    { name: 'does not animate under reduced motion', reduced: true, animations: 0 },
  ])('keeps the block element from skeleton to code and $name', ({ reduced, animations }) => {
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: reduced } as MediaQueryList)
    const { rerender } = render(
      <DiagramBlock kind="mermaid" target="skeleton" source="graph" code={code} />,
    )
    const before = block()
    expect(before.dataset.state).toBe('skeleton')
    rerender(<DiagramBlock kind="mermaid" target="code" source="graph TD" code={code} />)
    expect(block()).toBe(before)
    expect(before.dataset.state).toBe('code')
    expect(document.querySelector('[data-slot="skeleton"]')).toBeNull()
    expect(animate).toHaveBeenCalledTimes(animations)
    if (animations > 0) expect(animate.mock.calls[0]![0]).toEqual(GROWN)
  })

  it('keeps the skeleton until MermaidDiagram reports success or error', () => {
    const { rerender } = render(
      <DiagramBlock kind="mermaid" target="skeleton" source="graph" code={code} />,
    )
    rerender(<DiagramBlock kind="mermaid" target="diagram" source="graph TD" code={code} />)
    expect(block().dataset.state).toBe('skeleton')
    act(() => report!('pending'))
    expect(block().dataset.state).toBe('skeleton')
    expect(animate).not.toHaveBeenCalled()
    act(() => report!('success'))
    expect(block().dataset.state).toBe('diagram')
    expect(animate).toHaveBeenCalledTimes(1)
  })
})
