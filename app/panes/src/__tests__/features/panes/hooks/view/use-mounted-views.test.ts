import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useMountedViews } from '@/features/panes/hooks/view/use-mounted-views'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'
import { createLeaf } from '@/features/panes/lib/layout/pane-layout'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const views = [
  { id: 'showing', showing: true, layout: createLeaf('p1') },
  { id: 'parked', showing: false, layout: createLeaf('p2') },
]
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

  it('mounts the showing view at once and a parked view in a later slot', async () => {
    const { result } = renderHook(() => useMountedViews(views))
    expect(ids(result.current)).toEqual(['showing'])

    await runIdleSlots()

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

  it('leaves a parked view with nothing in it unmounted until it is shown', async () => {
    resetWindowPaneStoreForTests()
    const empty = { id: 'stage', showing: false, layout: createLeaf(ROOT_PANE_ID) }
    const { result, rerender } = renderHook((slots) => useMountedViews(slots), {
      initialProps: [...views, empty],
    })

    await runIdleSlots()
    expect(ids(result.current)).toEqual(['showing', 'parked'])

    rerender([...views, { ...empty, showing: true }])
    expect(ids(result.current)).toEqual(['showing', 'parked', 'stage'])
  })
})
