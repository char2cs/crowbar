import { beforeEach, describe, expect, it } from 'vitest'
import { resolveHomeRowScope } from '@/core/entities/sidebar/home-rows'
import {
  chatEntity,
  projectDTO,
  putEntities,
  resetEntities,
  seedHomeTree,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetEntities()
  seedHomeTree('p1', {
    chats: [{ id: 'c-home', title: 'Plan', order: 0 }],
    folders: [{ id: 'f-home', name: 'Notes', order: 1 }],
  })
})

describe('a row of a Space', () => {
  it('is no row when the store does not hold it', () => {
    expect(resolveHomeRowScope('nowhere')).toBeNull()
  })

  it('resolves a thread or folder to its Space, whose id is the root key', () => {
    expect(resolveHomeRowScope('c-home')).toEqual({
      kind: 'chat',
      projectId: 'p1',
      homeWorkspaceId: 'p1',
    })
    expect(resolveHomeRowScope('f-home')).toMatchObject({ kind: 'folder', projectId: 'p1' })
  })

  it('resolves a thread of a remote host, whose rows are stored under a host-qualified key', () => {
    putEntities('space', [projectDTO({ id: 'p2', hostId: 'remote-1' })], 'remote-1')
    putEntities('chat', [chatEntity({ id: 'c-remote', projectId: 'p2', title: 'Far' })], 'remote-1')
    expect(resolveHomeRowScope('c-remote')).toEqual({
      kind: 'chat',
      projectId: 'p2',
      homeWorkspaceId: 'p2',
    })
  })
})
