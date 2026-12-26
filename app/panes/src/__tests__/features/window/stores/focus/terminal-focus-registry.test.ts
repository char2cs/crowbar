import { describe, expect, it, vi } from 'vitest'
import { TerminalFocusRegistry } from '@/features/window/stores/focus/terminal-focus-registry'

describe('TerminalFocusRegistry', () => {
  it.each([
    ['nothing registered', [], [], []],
    ['the only terminal', ['a'], [], ['a']],
    ['the latest of two terminals', ['a', 'b'], [], ['b']],
    ['the earlier terminal once the latest is cleared', ['a', 'b'], ['b'], ['a']],
    ['nothing once the only terminal is cleared', ['a'], ['a'], []],
  ])('requestFocus focuses %s', (_name, registered, cleared, expected) => {
    const registry = new TerminalFocusRegistry()
    const handlers = new Map(registered.map((id) => [id, vi.fn()]))
    for (const [id, handler] of handlers) registry.register(id, handler)
    for (const id of cleared) registry.clear(id)

    registry.requestFocus()

    const focused = [...handlers].filter(([, handler]) => handler.mock.calls.length > 0)
    expect(focused.map(([id]) => id)).toEqual(expected)
  })

  it('moves a re-registered terminal to the front of the focus order', () => {
    const registry = new TerminalFocusRegistry()
    const first = vi.fn()
    registry.register('a', first)
    registry.register('b', vi.fn())
    registry.register('a', first)

    registry.requestFocus()

    expect(first).toHaveBeenCalledOnce()
  })
})
