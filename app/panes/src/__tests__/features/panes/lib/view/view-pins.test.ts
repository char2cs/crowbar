import { describe, expect, it } from 'vitest'
import { pinView, settlePinnedOrder, unpinView } from '@/features/panes/lib/view/view-pins'
import type { ViewState } from '@/features/panes/types/view/view-state'
import { threeViewsState } from '@/__tests__/__fixtures__/panes/view-state'

const order = (state: Pick<ViewState, 'viewOrder'>) => state.viewOrder

describe('pinView', () => {
  it('moves the pinned view to the end of the pinned group', () => {
    const state = threeViewsState()
    pinView(state, 'v3')
    pinView(state, 'v2')
    expect(order(state)).toEqual(['v3', 'v2', 'v1'])
    expect(state.views.v2.pinned).toBe(true)
  })

  it.each([
    ['an unknown view', 'missing'],
    ['an already pinned view', 'v1'],
  ])('leaves the order alone for %s', (_, viewId) => {
    const state = threeViewsState()
    state.views.v1.pinned = true
    pinView(state, viewId)
    expect(order(state)).toEqual(['v1', 'v2', 'v3'])
  })
})

describe('unpinView', () => {
  it('drops the flag and files the view at the start of the unpinned rest', () => {
    const state = threeViewsState()
    pinView(state, 'v3')
    pinView(state, 'v2')
    unpinView(state, 'v3')
    expect(order(state)).toEqual(['v2', 'v3', 'v1'])
    expect(state.views.v3.pinned).toBeUndefined()
  })

  it('ignores a view that is not pinned', () => {
    const state = threeViewsState()
    unpinView(state, 'v2')
    expect(order(state)).toEqual(['v1', 'v2', 'v3'])
  })
})

describe('settlePinnedOrder', () => {
  it('gathers pinned views at the front, keeping each group in order', () => {
    const state = threeViewsState()
    state.views.v3.pinned = true
    settlePinnedOrder(state)
    expect(order(state)).toEqual(['v3', 'v1', 'v2'])
  })

  it('does not replace an order that is already settled', () => {
    const state = threeViewsState()
    const before = state.viewOrder
    settlePinnedOrder(state)
    expect(state.viewOrder).toBe(before)
  })
})
