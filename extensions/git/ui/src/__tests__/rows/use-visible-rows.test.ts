import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useVisibleRows } from '@/rows/use-visible-rows'

function listAt(tops: { top: number }) {
  const list = document.createElement('div')
  const block = document.createElement('div')
  block.append(document.createElement('p'), document.createElement('p'))
  list.append(block)
  block.getBoundingClientRect = () => new DOMRect(0, 0, 100, 20)
  list.getBoundingClientRect = () => new DOMRect(0, tops.top, 100, 10_000)
  return list
}

describe('useVisibleRows', () => {
  it('follows the list as the page scrolls', () => {
    const tops = { top: 0 }
    const listRef = { current: listAt(tops) }
    const { result } = renderHook(() => useVisibleRows(listRef, 1_000))
    const onScreen = Math.ceil(window.innerHeight / 10)
    expect(result.current).toEqual({ first: 0, last: onScreen + 20, rowHeight: 10 })

    tops.top = -1_000
    act(() => void document.dispatchEvent(new Event('scroll')))

    expect(result.current).toEqual({ first: 80, last: onScreen + 120, rowHeight: 10 })
  })
})
