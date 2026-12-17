import { beforeEach, describe, expect, it } from 'vitest'
import { useBrowserAgentStore } from '@/features/browser/lib/agent-activity-store'

const active = () => useBrowserAgentStore.getState().active

describe('browser agent activity store', () => {
  beforeEach(() => useBrowserAgentStore.setState({ active: {} }))

  it.each([
    {
      name: 'counts overlapping operations on a tab and clears it when the last one ends',
      calls: [
        ['begin', 't1'],
        ['begin', 't1'],
        ['begin', 't2'],
        ['end', 't1'],
        ['end', 't1'],
      ] as const,
      expected: { t2: 1 },
    },
    {
      name: 'keeps a tab active while an operation is still running',
      calls: [
        ['begin', 't1'],
        ['begin', 't1'],
        ['begin', 't2'],
        ['end', 't1'],
      ] as const,
      expected: { t1: 1, t2: 1 },
    },
    {
      name: 'ignores an end for a tab that never began',
      calls: [['end', 'ghost']] as const,
      expected: {},
    },
  ])('$name', ({ calls, expected }) => {
    const actions = useBrowserAgentStore.getState()
    calls.forEach(([action, tab]) => actions[action](tab))
    expect(active()).toEqual(expected)
  })
})
