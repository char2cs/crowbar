import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/failure/remote-loopback-notice'
import { toast } from '@/features/window/stores/notice/toast-store'
import { refuseRemoteLoopback } from '@/lib/workspace/workspace-link'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'

let info: ReturnType<typeof vi.spyOn>

beforeEach(() => {
  resetHostWorld()
  info = vi.spyOn(toast, 'info').mockReturnValue('')
  installRemoteLoopbackNotice()
  loadProjects(projectOn('p-remote', 'h1'))
  recordWorkspaceScope({ projectId: 'p-remote', repoId: 'r', wsId: 'w-remote' })
})

afterEach(() => {
  info.mockRestore()
  resetHostWorld()
})

describe('remote loopback notice', () => {
  it.each([
    [
      'a paired host',
      () => pairRemoteHost('h1', 'Build box'),
      'This link is on Build box, not this computer',
    ],
    ['an unnamed host', () => undefined, 'This link is on its workspace’s host, not this computer'],
  ])('names %s in the toast', (_, setUp, text) => {
    setUp()

    expect(refuseRemoteLoopback('http://localhost:3000/', 'w-remote')).toBe(true)

    expect(info.mock.calls[0]?.[0]).toContain(text)
  })
})
