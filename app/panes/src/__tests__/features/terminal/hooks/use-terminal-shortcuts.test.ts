import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useTerminalShortcuts } from '@/features/terminal/hooks/use-terminal-shortcuts'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const container = document.createElement('div')
const inner = container.appendChild(document.createElement('textarea'))

function press(key: string, init: KeyboardEventInit = {}) {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...init })
  inner.dispatchEvent(event)
  return event
}

const search = () => ({ isVisible: false, open: vi.fn(), close: vi.fn() })
const fontSize = () => useSettingsStore.getState().settings.terminalFontSize

describe('useTerminalShortcuts', () => {
  beforeEach(() => {
    document.body.appendChild(container)
    useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() })
  })

  afterEach(() => container.remove())

  it('opens search on Ctrl+F from inside the terminal', () => {
    const controls = search()
    renderHook(() => useTerminalShortcuts({ isActive: true, container, search: controls }))
    inner.focus()
    const event = press('f', { ctrlKey: true })
    expect(controls.open).toHaveBeenCalledOnce()
    expect(event.defaultPrevented).toBe(true)
  })

  it('closes a visible search on Escape', () => {
    const controls = { ...search(), isVisible: true }
    renderHook(() => useTerminalShortcuts({ isActive: true, container, search: controls }))
    press('Escape')
    expect(controls.close).toHaveBeenCalledOnce()
  })

  it.each([
    ['=', 2],
    ['+', 2],
    ['-', -2],
  ])('zooms the font on Ctrl+%s by %i', (key, delta) => {
    const before = fontSize()
    renderHook(() => useTerminalShortcuts({ isActive: true, container, search: search() }))
    inner.focus()
    press(key, { ctrlKey: true })
    expect(fontSize()).toBe(before + delta)
  })

  it('resets the font on Ctrl+0', () => {
    useSettingsStore.getState().updateSetting('terminalFontSize', 20)
    renderHook(() => useTerminalShortcuts({ isActive: true, container, search: search() }))
    inner.focus()
    press('0', { ctrlKey: true })
    expect(fontSize()).toBe(14)
  })

  it('does nothing while the terminal is not active', () => {
    const controls = search()
    renderHook(() => useTerminalShortcuts({ isActive: false, container, search: controls }))
    inner.focus()
    press('f', { ctrlKey: true })
    expect(controls.open).not.toHaveBeenCalled()
  })
})
