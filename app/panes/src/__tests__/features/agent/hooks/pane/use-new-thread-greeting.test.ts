import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useNewThreadGreeting } from '@/features/agent/hooks/pane/use-new-thread-greeting'

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('useNewThreadGreeting', () => {
  it('picks nothing while hidden, one line per showing, and keeps it between renders', () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 10, 25, 9))
    const random = vi.spyOn(Math, 'random').mockReturnValue(0.999)
    random.mockReturnValueOnce(0.5).mockReturnValueOnce(0)
    const view = renderHook(useNewThreadGreeting, { initialProps: { isVisible: false } })
    expect(view.result.current).toBe('')
    expect(random).not.toHaveBeenCalled()

    view.rerender({ isVisible: true })
    view.rerender({ isVisible: true })
    expect(view.result.current).toBe("Morning. What's first?")

    view.rerender({ isVisible: false })
    view.rerender({ isVisible: true })
    expect(view.result.current).toBe('Who hurt the build?')
  })
})
