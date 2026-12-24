import { afterEach, describe, expect, it, vi } from 'vitest'
import { keepCaretInView } from '@/features/agent/lib/keep-caret-in-view'

function caretAt(top: number) {
  const scroller = document.body.appendChild(document.createElement('div'))
  const text = scroller.appendChild(document.createTextNode('typed'))
  scroller.scrollTop = 500
  vi.spyOn(scroller, 'getBoundingClientRect').mockReturnValue({ top: 100, bottom: 400 } as DOMRect)
  vi.spyOn(Range.prototype, 'getBoundingClientRect').mockReturnValue({
    top,
    bottom: top + 20,
    height: 20,
  } as DOMRect)
  window.getSelection()?.collapse(text, 2)
  return scroller
}

afterEach(() => {
  vi.restoreAllMocks()
  document.body.replaceChildren()
})

describe('keepCaretInView', () => {
  it.each([
    { name: 'inside the view', top: 200, roomBelow: 0, scrollTop: 500 },
    { name: 'under the bottom edge', top: 420, roomBelow: 0, scrollTop: 548 },
    { name: 'too close to it for what hangs below', top: 360, roomBelow: 40, scrollTop: 528 },
    { name: 'over the top edge', top: 70, roomBelow: 0, scrollTop: 462 },
  ])('settles a caret $name', ({ top, roomBelow, scrollTop }) => {
    const scroller = caretAt(top)

    keepCaretInView(scroller, roomBelow)

    expect(scroller.scrollTop).toBe(scrollTop)
  })
})
