import { describe, expect, it } from 'vitest'
import {
  chatPaneIndex,
  isPaneEmpty,
  selectIsFocusedPaneEmpty,
  selectProjectViewIds,
} from '@/features/panes/lib/view/view-selectors'
import { buildViewState, twoViewsState } from '@/__tests__/__fixtures__/panes/view-state'

describe('chatPaneIndex', () => {
  it('maps each chat to the pane that shows it', () => {
    const { panes } = twoViewsState()
    expect(Object.fromEntries(chatPaneIndex(panes))).toEqual({
      'chat-a': 'a',
      'chat-b': 'b',
      'chat-c': 'c',
    })
  })

  it('answers the same index for the same panes object', () => {
    const { panes } = twoViewsState()
    expect(chatPaneIndex(panes)).toBe(chatPaneIndex(panes))
  })
})

describe('selectProjectViewIds', () => {
  const twoProjects = () =>
    buildViewState({
      views: [
        { id: 'v1', projectId: 'p1', panes: [{ id: 'a', chatId: 'chat-a' }] },
        { id: 'v2', projectId: 'p2', panes: [{ id: 'b', chatId: 'chat-b' }] },
        { id: 'v3', projectId: 'p1', panes: [{ id: 'c', chatId: 'chat-c' }] },
      ],
    })

  it.each([
    ['p1', ['v1', 'v3']],
    ['p2', ['v2']],
    ['nobody', []],
  ])('lists the views of project %s in row order', (projectId, expected) => {
    expect(selectProjectViewIds(twoProjects(), projectId)).toEqual(expected)
  })

  it('keeps the same array while the project’s ids do not change', () => {
    const state = twoProjects()
    const before = selectProjectViewIds(state, 'p1')
    const reordered = { ...state, viewOrder: ['v2', 'v1', 'v3'] }
    expect(selectProjectViewIds(reordered, 'p1')).toBe(before)
  })
})

describe('pane emptiness', () => {
  it.each([
    ['a pane with neither chat nor tabs', { chatId: null, editorTabIds: [] }, true],
    ['a pane with a chat', { chatId: 'c', editorTabIds: [] }, false],
    ['a pane with a tab', { chatId: null, editorTabIds: ['t'] }, false],
    ['no pane at all', undefined, false],
  ])('isPaneEmpty is %s', (_, pane, expected) => {
    expect(isPaneEmpty(pane)).toBe(expected)
  })

  it('selectIsFocusedPaneEmpty reads the active pane', () => {
    const state = buildViewState({ stage: [{ id: 'root-pane' }] })
    expect(selectIsFocusedPaneEmpty(state)).toBe(true)
    expect(selectIsFocusedPaneEmpty({ ...state, activePaneId: 'missing' })).toBe(false)
  })
})
