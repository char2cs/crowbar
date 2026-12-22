import { render, screen } from '@testing-library/react'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { beforeEach, describe, expect, it } from 'vitest'
import { Route } from '@/routes/_shell/ide/$projectId/$repoId/$wsId'
import { putLocalOperation } from '@/core/entities/operation/list/operations'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import {
  markProjectsSynced,
  resetEntities,
  workspaceDTO,
  putEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const WS_PATH = '/ide/p1/r1/w1'

function renderAt(path: string) {
  const root = createRootRoute()
  const landing = createRoute({
    getParentRoute: () => root,
    path: '/',
    component: () => <p>landing screen</p>,
  })
  const workspace = Route.update({
    id: '/_shell/ide/$projectId/$repoId/$wsId',
    path: '/ide/$projectId/$repoId/$wsId',
    getParentRoute: () => root,
  } as never)
  const router = createRouter({
    routeTree: root.addChildren([landing, workspace]),
    history: createMemoryHistory({ initialEntries: [path] }),
  })
  render(<RouterProvider router={router} />)
  return router
}

const mergeInto = (state: 'accepted' | 'running' | 'succeeded') =>
  putLocalOperation({
    id: 'merge1',
    kind: 'workspace.merge_into_parent',
    subject: { kind: 'workspace', id: 'w1' },
    projectId: 'p1',
    label: 'Merge',
    state,
    items: [],
    dismissed: false,
    version: 1,
    createdAt: '2026-10-31T12:00:00Z',
    updatedAt: '2026-10-31T12:00:00Z',
  })

describe('the workspace route guard', () => {
  beforeEach(() => {
    resetEntities()
    resetOperations()
  })

  it('sends an unknown workspace home once the projects have synced', async () => {
    markProjectsSynced()
    renderAt(WS_PATH)
    expect(await screen.findByText('landing screen')).toBeTruthy()
  })

  it.each([
    ['the projects have not synced', () => {}],
    [
      'the workspace is known',
      () => {
        markProjectsSynced()
        putEntities('workspace', [workspaceDTO({ id: 'w1' })])
      },
    ],
    [
      'a merge into the parent is running on it',
      () => {
        markProjectsSynced()
        mergeInto('running')
      },
    ],
  ])('stays on the workspace while %s', async (_name, arrange) => {
    arrange()
    const router = renderAt(WS_PATH)
    await router.load()
    expect(router.state.location.pathname).toBe(WS_PATH)
  })
})
