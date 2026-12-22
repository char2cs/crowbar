import { act, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const tree = vi.hoisted(() => ({
  onRevealInFinder: undefined as undefined | ((p: string) => void),
}))
vi.mock('@/features/file-explorer/components/tree/file-explorer-tree', () => ({
  FileExplorerTree: (props: { onRevealInFinder?: (path: string) => void }) => {
    tree.onRevealInFinder = props.onRevealInFinder
    return null
  },
}))

import { SidebarFilesPanel } from '@/components/layout/sidebar-panel/sidebar-files-panel'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

function focus(workspaceId: string, projectId: string) {
  recordWorkspaceScope({ projectId, repoId: 'r1', wsId: workspaceId })
  act(() =>
    useFocusedWorkspaceContextStore.setState({
      ...useFocusedWorkspaceContextStore.getInitialState(),
      projectId,
      workspaceId,
      rootPath: '/work/root',
    }),
  )
}

describe('SidebarFilesPanel reveal in Finder', () => {
  beforeEach(() => {
    tree.onRevealInFinder = undefined
    resetHostWorld()
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
    pairRemoteHost('host-1')
    loadProjects(projectOn('p-local', 'local'), projectOn('p-remote', 'host-1'))
  })
  afterEach(() => {
    act(() =>
      useFocusedWorkspaceContextStore.setState({
        ...useFocusedWorkspaceContextStore.getInitialState(),
      }),
    )
    resetHostWorld()
  })

  it.each([
    {
      name: 'offers it for a workspace on the local host',
      arrange: () => focus('ws-local', 'p-local'),
      offered: true,
    },
    {
      name: 'offers nothing for a workspace on a remote host',
      arrange: () => focus('ws-remote', 'p-remote'),
      offered: false,
    },
    {
      name: 'offers nothing while the workspace’s host is not known yet',
      arrange: () => {
        resetHostWorld()
        pairRemoteHost('host-1')
        focus('ws-local', 'p-local')
      },
      offered: false,
    },
  ])('$name', ({ arrange, offered }) => {
    arrange()
    render(<SidebarFilesPanel />)

    expect(typeof tree.onRevealInFinder).toBe(offered ? 'function' : 'undefined')
  })
})
