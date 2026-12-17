import { beforeEach, describe, expect, it } from 'vitest'
import { useBrowserAgentStore } from '@/features/browser/lib/agent-activity-store'

const active = () => useBrowserAgentStore.getState().active

describe('browser agent activity store', () => {
  beforeEach(() => useBrowserAgentStore.setState({ active: {} }))

  it('counts overlapping operations on a tab and clears it when the last one ends', () => {
    const { begin, end } = useBrowserAgentStore.getState()
    begin('t1')
    begin('t1')
    begin('t2')
    expect(active()).toEqual({ t1: 2, t2: 1 })
    end('t1')
    expect(active()).toEqual({ t1: 1, t2: 1 })
    end('t1')
    expect(active()).toEqual({ t2: 1 })
  })

  it('ignores an end for a tab that never began', () => {
    useBrowserAgentStore.getState().end('ghost')
    expect(active()).toEqual({})
  })
})
