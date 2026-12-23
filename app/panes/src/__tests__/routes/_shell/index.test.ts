import { afterEach, describe, it, expect, beforeEach } from 'vitest'
import { isRedirect } from '@tanstack/react-router'
import { Route } from '@/routes/_shell/index'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import {
  markProjectsSynced,
  projectDTO,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

function runBeforeLoad(): unknown {
  try {
    ;(Route.options.beforeLoad as () => void)()
    return null
  } catch (err) {
    return err
  }
}

const target = (err: unknown) => (err as { options: unknown }).options

describe('_shell/index beforeLoad', () => {
  beforeEach(() => {
    resetEntities()
    useProjectStore.setState({ activeProjectId: '' })
  })
  afterEach(() => {
    useHostConfigStore.setState({ hosts: [] })
  })

  it.each([
    ['the active project', 'p2', 'p2'],
    ['the first project when none is active', '', 'p1'],
  ])('redirects to the home route of %s', (_name, active, expected) => {
    seedProjects([projectDTO({ id: 'p1', order: 0 }), projectDTO({ id: 'p2', order: 1 })])
    useProjectStore.setState({ activeProjectId: active })
    const err = runBeforeLoad()
    expect(isRedirect(err)).toBe(true)
    expect(target(err)).toMatchObject({
      to: '/ide/$spaceId',
      params: { spaceId: expected },
    })
  })

  it('sends an install with no host to the add-host screen', () => {
    markProjectsSynced()
    expect(target(runBeforeLoad())).toMatchObject({ to: '/add-host' })
  })

  it('stays on the landing while the local daemon has not listed its Spaces', () => {
    expect(runBeforeLoad()).toBeNull()
  })

  it('stays on the landing while a paired host has listed no project yet', () => {
    useHostConfigStore.getState().addHost({
      id: 'h1',
      name: 'h1',
      endpoint: 'h1.lan:9443',
      pairedFingerprint: 'ff',
      clientId: 'client-h1',
    })
    expect(runBeforeLoad()).toBeNull()
  })
})
