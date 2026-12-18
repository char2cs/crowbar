import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useResizeIndicator } from '@/components/ui/table/resize/use-resize-indicator'

describe('useResizeIndicator', () => {
  it('shows the indicator at an offset and hides it again', () => {
    const element = document.createElement('div')
    const { result } = renderHook(() => useResizeIndicator({ current: element }))

    result.current.showAt(42)
    expect(element.style.display).toBe('block')
    expect(element.style.left).toBe('42px')

    result.current.hide()
    expect(element.style.display).toBe('none')
    expect(element.style.left).toBe('')
  })

  it.each([['showAt'], ['hide']] as const)('ignores %s without an element', (method) => {
    const { result } = renderHook(() => useResizeIndicator({ current: null }))

    expect(() => result.current[method](1)).not.toThrow()
  })

  it('keeps the same controls between renders', () => {
    const ref = { current: document.createElement('div') }
    const { result, rerender } = renderHook(() => useResizeIndicator(ref))
    const first = result.current

    rerender()

    expect(result.current).toBe(first)
  })
})
