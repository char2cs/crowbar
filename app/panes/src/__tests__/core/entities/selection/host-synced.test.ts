import { beforeEach, describe, expect, it } from 'vitest'
import { isHostSynced } from '@/core/entities/selection/host-synced'
import { entityStore } from '@/core/entities/entity/entity-store'
import { hostScope } from '@/core/stream/scope/host-scope'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const load = (...scopes: string[]) =>
  entityStore.setState({
    loaded: Object.fromEntries(scopes.map((scope) => [hostScope('local', scope), true as const])),
  })

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1' })])
  putEntities('space', [projectDTO({ id: 'far', hostId: 'h1' })], 'h1')
})

describe('isHostSynced', () => {
  it.each([
    ['nothing is loaded', [], false],
    ['a listed Space is still loading', ['spaces'], false],
    ['the list and every one of its Spaces are loaded', ['spaces', 'space:s1'], true],
  ])('answers for a host when %s', (_, scopes, synced) => {
    load(...scopes)

    expect(isHostSynced(entityStore.getState(), 'local')).toBe(synced)
  })
})
