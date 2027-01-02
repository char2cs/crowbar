import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { openThread } from '@/features/window/lib/open-thread'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

beforeEach(() => resetWindowPaneStoreForTests())
afterEach(leaveShell)

const shownChats = () =>
  Object.values(windowPaneStore.getState().panes).flatMap(({ chatId }) => chatId ?? [])

describe('openThread', () => {
  it('asks the shell, which owns what is shown', () => {
    const post = vi.fn()
    enterShell().post = post

    openThread('t2', 't1')

    expect(JSON.parse(post.mock.calls[0]![0] as string)).toMatchObject({
      kind: 'pane.open',
      typeId: 'core.chat',
      params: { threadId: 't2' },
    })
    expect(shownChats()).toEqual([])
  })

  it('shows it itself in a browser', () => {
    openThread('t2', 't1')
    expect(shownChats()).toEqual(['t2'])
  })
})
