import { knowThread } from '@/__tests__/__fixtures__/workspace/known-threads'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/remote-loopback-notice'
import { toast } from '@/features/window/stores/notice/toast-store'
import { openWorkspaceLink } from '@/lib/workspace/workspace-link'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

let info: ReturnType<typeof vi.spyOn>

beforeEach(() => {
  resetHostWorld()
  info = vi.spyOn(toast, 'info').mockReturnValue('')
  installRemoteLoopbackNotice()
  loadProjects(projectOn('p-remote', 'h1'))
  knowThread({ projectId: 'p-remote', repoId: 'r', wsId: 'w-remote' })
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
  ])('names %s in the toast', async (_, setUp, text) => {
    setUp()

    await openWorkspaceLink('http://localhost:3000/', 'w-remote')

    expect(info.mock.calls[0]?.[0]).toContain(text)
  })
})
