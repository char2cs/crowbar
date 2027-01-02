import { beforeEach, describe, expect, it, vi } from 'vitest'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { placeDraft } from '@/entries/chat-pane/draft/place-draft'
import {
  heldFooterValues,
  setFooterValue,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { fillPane } from '@/features/panes/lib/view/view-ops'
import { initialViewState } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const ID = 'draft-1'
const draft = { spaceId: 's1', folderId: 'shop', parentThreadId: '', mode: 'new' as const }

beforeEach(() => {
  localStorage.clear()
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((state) => {
    Object.assign(state, initialViewState())
    fillPane(state, ROOT_PANE_ID, { chatId: ID, runnerId: null, projectId: '' })
    return state
  })
  windowPaneStore.getState().paneActions.holdDraftTarget(ID, draft)
  setFooterValue(ID, 'git', 'remote', 'main')
})

describe('placeDraft', () => {
  it.each([
    { name: 'another folder', to: 'api', told: [{ folderId: 'api' }], keeps: false },
    { name: 'the space itself', to: '', told: [{}], keeps: false },
    { name: 'where it already is', to: 'shop', told: [], keeps: true },
  ])('moves the draft to $name and tells the shell', ({ to, told, keeps }) => {
    const setParams = vi.fn()
    placeDraft({ setParams }, ID, to)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.draft?.folderId).toBe(to)
    const base = { threadId: ID, spaceId: 's1', mode: 'new' }
    expect(setParams.mock.calls).toEqual(told.map((place) => [{ ...base, ...place }]))
    expect(heldFooterValues(ID)?.git !== undefined).toBe(keeps)
  })
})
