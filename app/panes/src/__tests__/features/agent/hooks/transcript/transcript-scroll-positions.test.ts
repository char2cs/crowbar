import { beforeEach, describe, expect, it } from 'vitest'
import {
  clearScrollPosition,
  getScrollPosition,
  setScrollPosition,
} from '@/features/agent/hooks/transcript/transcript-scroll-positions'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'

describe('transcript-scroll-positions', () => {
  beforeEach(() => {
    for (const id of ['c1', 'c2']) clearScrollPosition(id)
  })

  it.each([['never-seen'], ['c2']])('returns null for chat %s with no saved position', (id) => {
    expect(getScrollPosition(id)).toBeNull()
  })

  it('writes and reads back a position for that chat only', () => {
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })
    setScrollPosition('c2', { stuck: true, distanceFromBottom: 0 })

    expect(getScrollPosition('c1')).toEqual({ stuck: false, distanceFromBottom: 240 })
    expect(getScrollPosition('c2')).toEqual({ stuck: true, distanceFromBottom: 0 })
  })

  it('replaces a previous entry rather than merging it', () => {
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })
    setScrollPosition('c1', { stuck: true, distanceFromBottom: 400 })

    expect(getScrollPosition('c1')).toEqual({ stuck: true, distanceFromBottom: 400 })
  })

  it('clearScrollPosition forgets the entry', () => {
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })

    clearScrollPosition('c1')

    expect(getScrollPosition('c1')).toBeNull()
  })

  it('survives the workspace store that was live when it was written being replaced by a new one', () => {
    const before = createWorkspaceStore('w1')
    void before
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 500 })

    const after = createWorkspaceStore('w1')
    void after

    expect(getScrollPosition('c1')).toEqual({ stuck: false, distanceFromBottom: 500 })
  })
})
