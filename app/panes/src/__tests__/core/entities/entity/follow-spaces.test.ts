import { beforeEach, describe, expect, it, vi } from 'vitest'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
import { applyEntityFrame, entityStore } from '@/core/entities/entity/entity-store'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const held = vi.hoisted(() => new Set<string>())

vi.mock('@/core/stream/stream', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/core/stream/stream')>()),
  holdScope: (hostId: string, scope: string) => {
    held.add(`${hostId} ${scope}`)
    return () => held.delete(`${hostId} ${scope}`)
  },
}))

beforeEach(() => {
  held.clear()
  resetEntities()
})

describe('followSpaces', () => {
  it('holds one scope per Space of each host until the Space is gone or it stops', () => {
    putEntities('space', [projectDTO({ id: 's1' })])
    const stop = followSpaces()
    putEntities('space', [projectDTO({ id: 's2', hostId: 'h1' })], 'h1')
    expect([...held]).toEqual(['local space:s1', 'h1 space:s2'])

    applyEntityFrame('local', { t: 'entity', scope: 'spaces', kind: 'space', id: 's1', gone: true })
    expect([...held]).toEqual(['h1 space:s2'])

    stop()
    expect([...held]).toEqual([])
    expect(Object.keys(entityStore.getState().byKind.space)).toHaveLength(1)
  })
})
