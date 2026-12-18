import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook } from '@testing-library/react'
import { pressHandledByContent } from '@/__tests__/__fixtures__/key-content-handled'
import { useZoomKeyboard } from '@/features/keymaps/hooks/use-zoom-keyboard'

vi.mock('@/lib/bridge/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/bridge/platform')>()),
  IS_MAC: false,
  APPLE_KEYBOARD: false,
}))

vi.mock('@/features/keymaps/hooks/use-effective-keymap', () => ({
  useEffectiveChordMap: () => ({
    'agent.zoomIn': 'mod+=',
    'agent.zoomOut': 'mod+-',
    'agent.zoomReset': 'mod+0',
  }),
}))

const zoomIn = vi.fn()
const zoomOut = vi.fn()
const resetZoom = vi.fn()
vi.mock('@/features/window/stores/layout/zoom-store', () => ({
  useZoomStore: {
    getState: () => ({ actions: { zoomIn, zoomOut, resetZoom } }),
  },
}))

function dispatchKeydown(init: KeyboardEventInit): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { cancelable: true, bubbles: true, ...init })
  window.dispatchEvent(event)
  return event
}

describe('useZoomKeyboard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it.each([
    ['in', '=', zoomIn],
    ['out', '-', zoomOut],
    ['reset', '0', resetZoom],
  ])('zooms %s on its chord and prevents default', (_label, key, action) => {
    renderHook(() => useZoomKeyboard())
    const event = dispatchKeydown({ key, ctrlKey: true })
    expect(action).toHaveBeenCalledTimes(1)
    expect(event.defaultPrevented).toBe(true)
  })

  it('does not fire again on an OS key-repeat while the chord is held down', () => {
    renderHook(() => useZoomKeyboard())
    dispatchKeydown({ key: '=', ctrlKey: true })
    dispatchKeydown({ key: '=', ctrlKey: true, repeat: true })
    dispatchKeydown({ key: '=', ctrlKey: true, repeat: true })
    expect(zoomIn).toHaveBeenCalledTimes(1)
  })

  it('does not fire without the modifier', () => {
    renderHook(() => useZoomKeyboard())
    dispatchKeydown({ key: '=' })
    dispatchKeydown({ key: '-' })
    dispatchKeydown({ key: '0' })
    expect(zoomIn).not.toHaveBeenCalled()
    expect(zoomOut).not.toHaveBeenCalled()
    expect(resetZoom).not.toHaveBeenCalled()
  })

  it('leaves a chord the focused content already handled', () => {
    renderHook(() => useZoomKeyboard())
    pressHandledByContent({ key: '=', ctrlKey: true })
    expect(zoomIn).not.toHaveBeenCalled()
  })

  it('removes the listener on unmount', () => {
    const { unmount } = renderHook(() => useZoomKeyboard())
    unmount()
    dispatchKeydown({ key: '=', ctrlKey: true })
    expect(zoomIn).not.toHaveBeenCalled()
  })
})
