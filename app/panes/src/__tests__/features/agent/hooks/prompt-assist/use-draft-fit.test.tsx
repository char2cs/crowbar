import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { layOut, observeResizes, rect } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { useDraftFit } from '@/features/agent/hooks/prompt-assist/use-draft-fit'

const boxed = (height: number, bottom = height) => {
  const box = { ...rect, height, bottom }
  return { ...box, toJSON: () => box } as DOMRect
}

function Card({ onHeight }: { onHeight?: (height: number) => void }) {
  const sheet = useDraftFit(onHeight)
  return (
    <div data-testid="card">
      <div data-testid="doc">
        <div data-testid="sheet" ref={sheet}>
          <p data-testid="line" />
        </div>
      </div>
    </div>
  )
}

function drawn(heights: Record<string, number>) {
  const observed = observeResizes()
  const onHeight = vi.fn()
  render(<Card onHeight={onHeight} />)
  for (const [id, height] of Object.entries(heights)) {
    vi.spyOn(screen.getByTestId(id), 'getBoundingClientRect').mockReturnValue(boxed(height))
  }
  const sheet = screen.getByTestId('sheet')
  const resize = () => act(() => observed.get(sheet)!([], {} as ResizeObserver))
  return { onHeight, resize }
}

afterEach(() => {
  Reflect.deleteProperty(Range.prototype, 'getBoundingClientRect')
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('useDraftFit', () => {
  it.each([
    [420, 470],
    [140, 190],
  ])('asks for the card its %ipx of text needs', (text, wanted) => {
    const { onHeight, resize } = drawn({ card: 300, doc: 250, sheet: text })

    resize()

    expect(onHeight.mock.calls).toEqual([[wanted]])
  })

  it('keeps a caret on an empty line above the bar when the text outgrows the card', () => {
    const { resize } = drawn({ doc: 250 })
    const doc = screen.getByTestId('doc')
    const line = screen.getByTestId('line')
    layOut(doc, { scrollHeight: 600, clientHeight: 250 })
    vi.spyOn(line, 'getBoundingClientRect').mockReturnValue(boxed(24, 270))
    Range.prototype.getBoundingClientRect = () => boxed(0)
    window.getSelection()!.collapse(line, 0)

    resize()

    expect(doc.scrollTop).toBe(28)
  })
})
