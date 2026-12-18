import { beforeEach, describe, expect, it } from 'vitest'
import {
  publishFocusedWorkspaceContext,
  useFocusedWorkspaceContextStore,
} from '@/features/window/stores/focus/focused-workspace-context-store'

const EMPTY = { projectId: null, workspaceId: null, isProjectHome: false, rootPath: '' }

describe('focused workspace context store', () => {
  beforeEach(() => {
    useFocusedWorkspaceContextStore.setState(EMPTY)
  })

  it.each([
    ['a workspace', { projectId: 'p1', workspaceId: 'w1', isProjectHome: false, rootPath: '/w1' }],
    [
      'a project home',
      { projectId: 'p1', workspaceId: null, isProjectHome: true, rootPath: '/p1' },
    ],
  ])('publishes %s as the focused context', (_name, next) => {
    publishFocusedWorkspaceContext(next)
    expect(useFocusedWorkspaceContextStore.getState()).toMatchObject(next)
  })

  it('keeps the same state object when the published context is unchanged', () => {
    const before = useFocusedWorkspaceContextStore.getState()
    publishFocusedWorkspaceContext({ ...EMPTY })
    expect(useFocusedWorkspaceContextStore.getState()).toBe(before)
  })
})
