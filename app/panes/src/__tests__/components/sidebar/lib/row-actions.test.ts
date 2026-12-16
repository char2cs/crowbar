import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { performRenameChat, performRenameProject } from '@/components/sidebar/lib/row-actions'
import {
  destroyHostRuntime,
  getHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/stores/host-runtime-registry'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'
import { toast } from '@/features/window/stores/toast-store'
import { resetChatStore } from '@/__tests__/__fixtures__/agent-chat'
import type * as api from '@/lib/api'
import * as agentApi from '@/features/agent/api/agent-chat-commands'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/reports'
import { resetEntities, seedRepos } from '@/__tests__/__fixtures__/sidebar-entities'
import { readSelect, selectRepos } from '@/core/entities/select'

vi.mock('@/features/agent/api/agent-chat-commands', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/agent-chat-commands')>()),
  renameChat: vi.fn().mockResolvedValue(undefined),
}))

vi.spyOn(toast, 'error').mockImplementation(() => '')
vi.spyOn(toast, 'success').mockImplementation(() => '')

vi.mock('@/lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof api>()),
}))

describe('row-actions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetChatStore()
    resetEntities()
    seedRepos([
      {
        id: 'repo-1',
        projectId: 'proj-1',
        name: 'repo',
        avatarLabel: 'R',
        avatarColor: 'bg-indigo-700',
        defaultWorkspaceId: 'ws-home',
        defaultBranch: 'main',
        defaultWorking: false,
        workspaces: [{ id: 'ws-1', branch: 'feature-x', age: '' }],
        folders: [{ id: 'folder-1', repoId: 'repo-1', name: 'Bugs', order: 0 }],
        chats: [{ id: 'chat-1', repoId: 'repo-1', title: 'Fix the parser', order: 0 }],
      },
    ])
  })

  it('renaming a chat row calls renameChat, not renameWorkspaceBranch', async () => {
    await performRenameChat('chat-1', 'Parser rewrite')
    expect(agentApi.renameChat).toHaveBeenCalledWith('ws-home', 'chat-1', 'Parser rewrite')
  })

  it('renaming a chat to its current title is a no-op', async () => {
    await performRenameChat('chat-1', 'Fix the parser')
    expect(agentApi.renameChat).not.toHaveBeenCalled()
  })

  it('submitting an untitled chat’s placeholder label unedited is a no-op', async () => {
    seedRepos([
      {
        ...readSelect(selectRepos)[0],
        chats: [{ id: 'chat-1', repoId: 'repo-1', title: '', order: 0 }],
      },
    ])
    await performRenameChat('chat-1', 'Untitled chat')
    expect(agentApi.renameChat).not.toHaveBeenCalled()
  })

  it('builds the repo-scoped URL from the repo’s own workspace, not the chat’s', async () => {
    seedRepos([
      {
        ...readSelect(selectRepos)[0],
        chats: [
          {
            id: 'chat-1',
            repoId: 'repo-1',
            title: 'Fix the parser',
            order: 0,
            workspaceId: 'ws-in-another-repo',
          },
        ],
      },
    ])
    await performRenameChat('chat-1', 'Parser rewrite')
    expect(agentApi.renameChat).toHaveBeenCalledWith('ws-home', 'chat-1', 'Parser rewrite')
  })
})

describe('a row action its host fails', () => {
  const statusOf = (hostId: string) => getHostRuntime(hostId)?.getState().status

  beforeEach(() => {
    vi.clearAllMocks()
    resetHostWorld()
    pairRemoteHost('h1', 'Studio Mac')
    loadProjects(projectOn('p-remote', 'h1'))
    getOrCreateHostRuntime('h1').getState().setStatus('up')
    Object.assign(window, { __TAURI_INTERNALS__: {} })
  })

  afterEach(() => {
    delete (window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__
    vi.unstubAllGlobals()
    destroyHostRuntime('h1')
    resetHostWorld()
  })

  it.each([
    [
      'a changed identity',
      502,
      { 'x-crowbar-proxy': 'host-identity-changed' },
      'Studio Mac is presenting a different identity — confirm it before pairing again',
    ],
    ['a refused credential (401)', 401, {}, 'Studio Mac needs to be paired again'],
  ])(
    'says %s needs pairing again, marks the host for repair, and asks it once',
    async (_, status, headers, message) => {
      const json = async () => ({ error: 'client is not paired' })
      const fetch = vi
        .fn()
        .mockResolvedValue({ ok: false, status, headers: new Headers(headers), json })
      vi.stubGlobal('fetch', fetch)
      const toasts = watchToasts()

      await performRenameProject('p-remote', 'renamed')

      expect(fetch).toHaveBeenCalledOnce()
      expectReported(toasts, 'Failed to rename project', message)
      expect(statusOf('h1')).toBe('needs-repair')
    },
  )

  it('says the projects are still loading, never why the host is unknown inside', async () => {
    resetHostWorld()
    pairRemoteHost('h1', 'Studio Mac')
    const fetch = vi.fn()
    vi.stubGlobal('fetch', fetch)
    const toasts = watchToasts()

    await performRenameProject('p-remote', 'renamed')

    expectReported(toasts, 'Failed to rename project', 'Still loading your projects')
    expect(fetch).not.toHaveBeenCalled()
  })
})
