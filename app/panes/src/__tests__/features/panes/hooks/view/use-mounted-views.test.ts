import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useMountedViews } from '@/features/panes/hooks/view/use-mounted-views'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'
import { createLeaf } from '@/features/panes/lib/layout/pane-layout'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const showingView = { id: 'showing', showing: true, layout: createLeaf('p1') }
const parkedView = { id: 'parked', showing: false, layout: createLeaf('p2') }
const views = [showingView, parkedView]
const ids = (mounted: { id: string }[]) => mounted.map((v) => v.id)

async function runIdleSlots() {
  await act(async () => {
    await vi.runAllTimersAsync()
  })
}

describe('useMountedViews', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    pendingChatSurfaces.setState({ pending: new Set() })
  })
  afterEach(() => vi.useRealTimers())

  it.each([
    {
      name: 'mounts the showing view at once and a parked view in a later slot',
      parked: 'p2',
      warmed: ['showing', 'parked'],
    },
    {
      name: 'leaves a parked view with nothing in it unmounted until it is shown',
      parked: ROOT_PANE_ID,
      warmed: ['showing'],
    },
  ])('$name', async ({ parked, warmed }) => {
    resetWindowPaneStoreForTests()
    const hidden = { ...parkedView, layout: createLeaf(parked) }
    const { result, rerender } = renderHook((slots) => useMountedViews(slots), {
      initialProps: [showingView, hidden],
    })
    expect(ids(result.current)).toEqual(['showing'])

    await runIdleSlots()
    expect(ids(result.current)).toEqual(warmed)

    rerender([showingView, { ...hidden, showing: true }])
    expect(ids(result.current)).toEqual(['showing', 'parked'])
  })

  it('holds parked views back while a chat surface is still waiting to commit', async () => {
    pendingChatSurfaces.getState().begin('p1')
    const { result } = renderHook(() => useMountedViews(views))

    await runIdleSlots()
    expect(ids(result.current)).toEqual(['showing'])

    await act(async () => pendingChatSurfaces.getState().end('p1'))
    await runIdleSlots()

    expect(ids(result.current)).toEqual(['showing', 'parked'])
  })
})
