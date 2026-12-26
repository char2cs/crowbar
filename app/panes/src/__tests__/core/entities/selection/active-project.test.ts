import { beforeEach, describe, expect, it } from 'vitest'
import { useProjectStore } from '@/core/entities/selection/active-project'

describe('useProjectStore', () => {
  beforeEach(() => {
    useProjectStore.setState({ activeProjectId: '' })
  })

  it.each([['p1'], ['p2'], ['']])('setActiveProject(%j) selects that project', (id) => {
    useProjectStore.getState().setActiveProject(id)
    expect(useProjectStore.getState().activeProjectId).toBe(id)
  })
})
