import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { performRenameChat, performRenameProject } from '@/components/sidebar/row/row-actions'
import {
  destroyHostRuntime,
  getHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/host-runtime-registry'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { toast } from '@/features/window/stores/notice/toast-store'
import { entityStore } from '@/core/entities/entity/entity-store'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import type * as api from '@/lib/project/api'
import * as agentApi from '@/features/agent/api/chat/agent-chat-commands'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'

vi.mock('@/features/agent/api/chat/agent-chat-commands', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/chat/agent-chat-commands')>()),
  renameChat: vi.fn().mockResolvedValue(undefined),
}))

vi.spyOn(toast, 'error').mockImplementation(() => '')
vi.spyOn(toast, 'success').mockImplementation(() => '')

vi.mock('@/lib/project/api', async (importOriginal) => ({
  ...(await importOriginal<typeof api>()),
}))

describe('row-actions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetChatStore()
    resetEntities()
    seedHomeTree('proj-1', { chats: [{ id: 'chat-1', title: 'Fix the parser', order: 0 }] })
  })

  it('renaming a chat row calls renameChat, not renameWorkspaceBranch', async () => {
    await performRenameChat('chat-1', 'Parser rewrite')
    expect(agentApi.renameChat).toHaveBeenCalledWith('proj-1', 'chat-1', 'Parser rewrite')
  })

  it('shows the new title at once and the old one again when the rename is refused', async () => {
    let refuse: (err: Error) => void = () => {}
    vi.mocked(agentApi.renameChat).mockReturnValueOnce(
      new Promise((_, reject) => {
        refuse = reject
      }),
    )
    const title = () => entityStore.getState().byKind.thread['chat-1']!.data.title

    const renaming = performRenameChat('chat-1', 'Parser rewrite')
    expect(title()).toBe('Parser rewrite')
    refuse(new Error('no'))
    await renaming
    expect(title()).toBe('Fix the parser')
  })

  it('renaming a chat to its current title is a no-op', async () => {
    await performRenameChat('chat-1', 'Fix the parser')
    expect(agentApi.renameChat).not.toHaveBeenCalled()
  })

  it('submitting an untitled chat’s placeholder label unedited is a no-op', async () => {
    seedHomeTree('proj-1', { chats: [{ id: 'chat-1', title: '', order: 0 }] })
    await performRenameChat('chat-1', 'Untitled chat')
    expect(agentApi.renameChat).not.toHaveBeenCalled()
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
