import { act, renderHook } from '@testing-library/react'
import type { NavigateFn } from '@tanstack/react-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useRedirectIfProjectMissing } from '@/components/layout/shell/use-redirect-if-project-missing'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const navigate = vi.fn()

function openRoute(projectId: string) {
  return renderHook(() => useRedirectIfProjectMissing(projectId, navigate as unknown as NavigateFn))
}

beforeEach(() => {
  navigate.mockReset()
  resetHostWorld()
})

describe('useRedirectIfProjectMissing', () => {
  it.each([
    {
      name: 'no remote host: leaves at the first synced list that lacks the project, not before it syncs',
      paired: false,
      initial: [],
      route: 'p1',
      synced: ['p2'],
      leaves: true,
    },
    {
      name: 'no remote host: leaves exactly once when the project is deleted while open',
      paired: false,
      initial: ['p1', 'p2'],
      route: 'p1',
      synced: ['p2'],
      leaves: true,
    },
    {
      name: 'a paired remote host: keeps a route to a project the synced list does not hold',
      paired: true,
      initial: [],
      route: 'p-remote',
      synced: ['p-local'],
      leaves: false,
    },
  ])('$name', ({ paired, initial, route, synced, leaves }) => {
    if (paired) pairRemoteHost('h1')
    if (initial.length) loadProjects(...initial.map((id) => projectOn(id, 'local')))
    openRoute(route)
    if (!initial.length && !paired) expect(navigate).not.toHaveBeenCalled()

    act(() => loadProjects(...synced.map((id) => projectOn(id, 'local'))))

    expect(navigate).toHaveBeenCalledTimes(leaves ? 1 : 0)
    if (leaves) expect(navigate).toHaveBeenCalledWith({ to: '/' })
  })
})
