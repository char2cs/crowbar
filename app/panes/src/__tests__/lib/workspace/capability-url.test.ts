import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import {
  chatBaseOn,
  chatTerminalsBaseForWorkspace,
  filesBaseForWorkspace,
  lspBaseForWorkspace,
  terminalsBaseForWorkspace,
  threadsBaseForWorkspace,
} from '@/lib/workspace/capability-url'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import { projectDTO, putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'

const space = (id: string, hostId = 'local') =>
  putEntities('space', [projectDTO({ id, hostId })], hostId)

const thread = (id: string, spaceId: string, hostId = 'local') =>
  putEntities('thread', [threadRecord({ thread: id, spaceId })], hostId)

beforeEach(() => {
  resetHostWorld()
  resetKnownThreads()
})
afterEach(() => resetHostWorld())

describe('capability URLs', () => {
  it.each([
    [filesBaseForWorkspace, 't1', '/v1/threads/t1/files'],
    [terminalsBaseForWorkspace, 't1', '/v1/threads/t1/terminals'],
    [lspBaseForWorkspace, 't1', '/v1/threads/t1/lsp'],
    [filesBaseForWorkspace, 's1', '/v1/spaces/s1/files'],
    [terminalsBaseForWorkspace, 's1', '/v1/spaces/s1/terminals'],
    [threadsBaseForWorkspace, 't1', '/v1/spaces/s1/threads'],
    [threadsBaseForWorkspace, 's1', '/v1/spaces/s1/threads'],
  ])('%o builds for %s', (build, key, url) => {
    space('s1')
    thread('t1', 's1')
    expect(build(key)).toBe(url)
  })

  it('goes to the host that holds the thread or the Space', () => {
    pairRemoteHost('host-1')
    space('s1', 'host-1')
    thread('t1', 's1', 'host-1')

    expect(filesBaseForWorkspace('t1')).toBe('crowbar://host-1/v1/threads/t1/files')
    expect(terminalsBaseForWorkspace('s1')).toBe('crowbar://host-1/v1/spaces/s1/terminals')
    expect(chatTerminalsBaseForWorkspace('t1', 't2')).toBe(
      'crowbar://host-1/v1/threads/t2/terminals',
    )
    expect(chatBaseOn('host-1', 't1')).toBe('crowbar://host-1/v1/spaces/s1/threads/t1')
  })

  it('never falls back to this machine for a key nothing lists while a host is paired', () => {
    pairRemoteHost('host-1')
    expect(() => filesBaseForWorkspace('t-unknown')).toThrow(HostNotResolvedError)
    expect(() => lspBaseForWorkspace('t-unknown')).toThrow(HostNotResolvedError)
  })

  it('refuses a thread route whose Space nothing names', () => {
    expect(() => threadsBaseForWorkspace('t-unknown')).toThrow(/no space known/)
    expect(() => chatBaseOn('local', 't-unknown')).toThrow(/no space known/)
  })

  it('encodes ids as single path segments', () => {
    thread('t/1', 's 1')
    expect(filesBaseForWorkspace('t/1')).toBe('/v1/threads/t%2F1/files')
    expect(chatBaseOn('local', 't/1')).toBe('/v1/spaces/s%201/threads/t%2F1')
  })
})
