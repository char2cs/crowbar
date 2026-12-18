import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useChordCapture } from '@/features/settings/hooks/field/use-chord-capture'

const press = (init: KeyboardEventInit) =>
  act(() => {
    window.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init }))
  })

describe('useChordCapture', () => {
  it('ignores keys until capturing starts', () => {
    const onCapture = vi.fn()
    renderHook(() => useChordCapture(onCapture))

    press({ key: 'k', ctrlKey: true })

    expect(onCapture).not.toHaveBeenCalled()
  })

  it('reports the next chord and stops capturing', () => {
    const onCapture = vi.fn()
    const { result } = renderHook(() => useChordCapture(onCapture))
    act(() => result.current.toggleCapturing())

    press({ key: 'k', ctrlKey: true })

    expect(onCapture).toHaveBeenCalledTimes(1)
    expect(result.current.capturing).toBe(false)
  })

  it.each([
    ['Escape is pressed', () => press({ key: 'Escape' })],
    ['it is toggled again', () => undefined],
  ])('stops capturing without reporting when %s', (_name, stop) => {
    const onCapture = vi.fn()
    const { result } = renderHook(() => useChordCapture(onCapture))
    act(() => result.current.toggleCapturing())

    stop()
    if (result.current.capturing) act(() => result.current.toggleCapturing())

    expect(onCapture).not.toHaveBeenCalled()
    expect(result.current.capturing).toBe(false)
  })
})
