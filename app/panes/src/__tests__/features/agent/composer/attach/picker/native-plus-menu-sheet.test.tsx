import { act, cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { NativePlusMenuSheet } from '@/features/agent/composer/attach/picker/native-plus-menu-sheet'

const chrome = vi.hoisted(() => ({
  show: vi.fn(),
  listener: null as null | ((intent: { type: string; id?: string }) => void),
}))

function listenToChrome(cb: typeof chrome.listener) {
  chrome.listener = cb
  return () => {
    chrome.listener = null
  }
}

vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativePlusMenu: chrome.show,
  onNativeChromeIntent: listenToChrome,
}))

const items = [{ id: 'photos', title: 'Photo library', icon: 'Images', hint: null, divider: false }]

afterEach(() => {
  cleanup()
  chrome.show.mockClear()
})

function draw(state: { open: boolean }) {
  const props = { ...state, title: 'Add', items, onPick: vi.fn(), onClose: vi.fn() }
  return { ...render(<NativePlusMenuSheet {...props} />), props }
}

describe('NativePlusMenuSheet', () => {
  it('hands the native chrome its rows while open and withdraws them on close', () => {
    const { unmount } = draw({ open: true })
    expect(chrome.show).toHaveBeenLastCalledWith({ open: true, title: 'Add', items })
    unmount()
    expect(chrome.show).toHaveBeenLastCalledWith({ open: false, title: 'Add', items: [] })
  })

  it('shows nothing and listens to nothing while closed', () => {
    draw({ open: false })
    expect(chrome.show).not.toHaveBeenCalled()
    expect(chrome.listener).toBeNull()
  })

  it.each([
    { intent: { type: 'pickPlusItem', id: 'photos' }, picked: ['photos'], closed: 0 },
    { intent: { type: 'closePlusMenu' }, picked: [], closed: 1 },
  ])('routes the intent $intent.type', ({ intent, picked, closed }) => {
    const { props } = draw({ open: true })
    act(() => chrome.listener?.(intent))
    expect(props.onPick.mock.calls.map(([id]) => id)).toEqual(picked)
    expect(props.onClose).toHaveBeenCalledTimes(closed)
  })
})
