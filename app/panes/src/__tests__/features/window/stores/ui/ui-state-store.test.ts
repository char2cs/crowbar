import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'

const TERMINAL_IDS = ['term-1', 'term-2']

describe('ui-state-store focus registry', () => {
  beforeEach(() => {
    for (const id of TERMINAL_IDS) useUIState.getState().clearTerminalFocus(id)
    useUIState.setState({ bottomPaneHeight: 240 })
  })

  it.each([
    ['calls the registered fn', ['term-1'], [], ['term-1']],
    ['is a no-op once the only terminal is cleared', ['term-1'], ['term-1'], []],
    [
      'falls back to the previously registered terminal',
      ['term-1', 'term-2'],
      ['term-2'],
      ['term-1'],
    ],
    ['focuses the most recently registered terminal', ['term-1', 'term-2'], [], ['term-2']],
  ])('requestTerminalFocus %s', (_name, registered, cleared, expectedFocused) => {
    const handlers = new Map(registered.map((id) => [id, vi.fn()]))
    for (const [id, handler] of handlers) useUIState.getState().registerTerminalFocus(id, handler)
    for (const id of cleared) useUIState.getState().clearTerminalFocus(id)

    useUIState.getState().requestTerminalFocus()

    const focused = [...handlers].filter(([, handler]) => handler.mock.calls.length === 1)
    expect(focused.map(([id]) => id)).toEqual(expectedFocused)
  })

  it('setBottomPaneHeight updates bottomPaneHeight', () => {
    useUIState.getState().setBottomPaneHeight(400)
    expect(useUIState.getState().bottomPaneHeight).toBe(400)
  })
})
