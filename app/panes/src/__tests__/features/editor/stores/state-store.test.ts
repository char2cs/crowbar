import { beforeEach, describe, expect, it } from 'vitest'
import { EDITOR_CONSTANTS } from '@/features/editor/lib/constants'
import { useEditorStateStore } from '@/features/editor/stores/state-store'

const pos = (line: number, column = 0) => ({ line, column, offset: line * 100 + column })
const actions = () => useEditorStateStore.getState().actions
const view = (line: number) => ({ cursor: pos(line), scrollTop: line, scrollLeft: 0 })

beforeEach(() => {
  actions().clearPositionCache()
  useEditorStateStore.setState({
    cursorPosition: pos(0),
    selection: undefined,
    activeEditorViewKey: null,
  })
})

describe('useEditorStateStore', () => {
  it('stores the cursor and selection', () => {
    const selection = { start: pos(1), end: pos(2) }
    actions().setCursorAndSelection(pos(2), selection)
    expect(useEditorStateStore.getState().cursorPosition).toEqual(pos(2))
    expect(useEditorStateStore.getState().selection).toEqual(selection)
  })

  it('does not publish an equal cursor and selection again', () => {
    actions().setCursorAndSelection(pos(2), { start: pos(1), end: pos(2) })
    const before = useEditorStateStore.getState()
    actions().setCursorAndSelection(pos(2), { start: pos(1), end: pos(2) })
    expect(useEditorStateStore.getState()).toBe(before)
  })

  it('does not publish an unchanged active view key again', () => {
    actions().setActiveEditorViewKey('pane:a')
    const before = useEditorStateStore.getState()
    actions().setActiveEditorViewKey('pane:a')
    expect(useEditorStateStore.getState()).toBe(before)
  })

  it('caches the cursor under the active view key and keeps its scroll', () => {
    actions().cacheViewStateForBuffer('v1', view(5))
    actions().setActiveEditorViewKey('v1')
    actions().setCursorAndSelection(pos(9))
    expect(actions().getCachedViewState('v1')).toEqual({
      cursor: pos(9),
      selection: undefined,
      scrollTop: 5,
      scrollLeft: 0,
    })
  })

  it('does not publish again for a cursor the active view already holds', () => {
    actions().setActiveEditorViewKey('v1')
    actions().setCursorAndSelection(pos(2))
    const before = useEditorStateStore.getState()
    actions().setCursorAndSelection(pos(2))
    expect(useEditorStateStore.getState()).toBe(before)
  })

  it('returns a copy of the cached cursor position', () => {
    actions().cacheViewStateForBuffer('v1', view(3))
    const cached = actions().getCachedPosition('v1')
    expect(cached).toEqual(pos(3))
    expect(cached).not.toBe(view(3).cursor)
    expect(actions().getCachedPosition('nope')).toBeNull()
  })

  it.each([
    ['pane:buf', 'buf'],
    ['buf', 'pane:buf'],
  ])('finds a view cached under %s through %s', (cachedKey, lookup) => {
    actions().cacheViewStateForBuffer(cachedKey, view(4))
    expect(actions().getCachedViewState(lookup)).toEqual(view(4))
  })

  it('evicts the oldest entry beyond the cache limit', () => {
    const limit = EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE
    for (let i = 0; i <= limit; i++) actions().cacheViewStateForBuffer(`k${i}`, view(i))
    expect(actions().getCachedViewState('k0')).toBeNull()
    expect(actions().getCachedViewState(`k${limit}`)).toEqual(view(limit))
  })

  it('updating an existing key does not evict', () => {
    const limit = EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE
    for (let i = 0; i < limit; i++) actions().cacheViewStateForBuffer(`k${i}`, view(i))
    actions().cacheViewStateForBuffer('k0', view(99))
    expect(actions().getCachedViewState('k0')).toEqual(view(99))
    expect(actions().getCachedViewState('k1')).toEqual(view(1))
  })

  it('clears one key or the whole cache', () => {
    actions().cacheViewStateForBuffer('a', view(1))
    actions().cacheViewStateForBuffer('b', view(2))
    actions().clearPositionCache('a')
    expect(actions().getCachedViewState('a')).toBeNull()
    expect(actions().getCachedViewState('b')).toEqual(view(2))
    actions().clearPositionCache()
    expect(actions().getCachedViewState('b')).toBeNull()
  })
})
