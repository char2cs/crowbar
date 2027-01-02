import { beforeEach, describe, expect, it } from 'vitest'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { announced } from '@/entries/chat-pane/draft/announced'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { fillPane } from '@/features/panes/lib/view/view-ops'
import { initialViewState } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

beforeEach(() => {
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((state) => {
    Object.assign(state, initialViewState())
    fillPane(state, ROOT_PANE_ID, { chatId: 'draft-1', runnerId: null, projectId: '' })
    return state
  })
})

describe('announced', () => {
  it('names a thread alone', () => {
    expect(announced('t1')).toEqual({ threadId: 't1' })
  })

  it('names a draft with the place it will be made in', () => {
    const place = { spaceId: 's1', folderId: 'shop', parentThreadId: '', mode: 'new' as const }
    windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', place)
    const told = { threadId: 'draft-1', spaceId: 's1', folderId: 'shop', mode: 'new' }
    expect(announced('draft-1')).toEqual(told)
  })
})
