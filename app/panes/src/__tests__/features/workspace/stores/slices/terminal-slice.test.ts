import { describe, it, expect, beforeEach } from 'vitest'
import { createStore } from 'zustand'
import { immer } from 'zustand/middleware/immer'
import {
  createTerminalSlice,
  type TerminalSlice,
} from '@/features/workspace/stores/slices/terminal-slice'

function makeStore() {
  return createStore<TerminalSlice>()(
    immer((set, get) =>
      createTerminalSlice(...([set, get, {}] as unknown as Parameters<typeof createTerminalSlice>)),
    ),
  )
}

describe('terminal-slice', () => {
  let store: ReturnType<typeof makeStore>
  beforeEach(() => {
    store = makeStore()
  })

  it('starts with no sessions and default layout', () => {
    expect(store.getState().terminalSessionIds.size).toBe(0)
    expect(store.getState().terminalLayout.widthMode).toBe('full')
    expect(store.getState().terminalLayout.tabLayout).toBe('horizontal')
  })

  it.each([
    ['registerSession adds the session ID', ['registerSession'], true],
    ['unregisterSession removes the session ID', ['registerSession', 'unregisterSession'], false],
  ] as const)('%s', (_name, calls, present) => {
    const actions = store.getState().terminalActions
    calls.forEach((call) => actions[call]('sess-1'))
    expect(actions.hasSession('sess-1')).toBe(present)
  })

  it('hasSession returns false for unknown sessions', () => {
    expect(store.getState().terminalActions.hasSession('not-here')).toBe(false)
  })

  it('setWidthMode updates the layout', () => {
    store.getState().terminalActions.setWidthMode('editor')
    expect(store.getState().terminalLayout.widthMode).toBe('editor')
  })
})
