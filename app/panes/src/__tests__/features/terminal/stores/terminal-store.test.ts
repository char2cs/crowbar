import { afterEach, describe, expect, it } from 'vitest'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'

describe('terminal store updateSession no-op skip', () => {
  afterEach(() => {
    useTerminalStore.setState({ sessions: new Map() })
  })

  it('does not reallocate the sessions map when every updated field is Object.is-equal to current', () => {
    useTerminalStore.getState().updateSession('session-a', {
      title: 'zsh',
      currentDirectory: '/Users/x',
    })
    const before = useTerminalStore.getState().sessions

    useTerminalStore.getState().updateSession('session-a', {
      title: 'zsh',
      currentDirectory: '/Users/x',
    })

    expect(useTerminalStore.getState().sessions).toBe(before)
  })

  it.each([
    ['a field actually changes', 'session-a', 'zsh', 'bash'],
    ['the session has no prior entry', 'session-new', undefined, 'zsh'],
  ])('reallocates and applies the update when %s', (_case, id, prior, title) => {
    if (prior) useTerminalStore.getState().updateSession(id, { title: prior })
    const before = useTerminalStore.getState().sessions

    useTerminalStore.getState().updateSession(id, { title })

    expect(useTerminalStore.getState().sessions).not.toBe(before)
    expect(useTerminalStore.getState().sessions.get(id)?.title).toBe(title)
  })
})
