import { afterEach, describe, expect, it, vi } from 'vitest'
import { followChatHosts } from '@/entries/follow-chat-hosts'
import { persistedHostOf } from '@/features/hosts/lib/host-placements'
import { hostStatusOf } from '@/features/hosts/lib/host-status'
import { getDB } from '@/lib/persistence/idb'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/remote-host'
import { chatEntity, putEntities, resetEntities } from '@/__tests__/__fixtures__/sidebar-entities'

const unreachable = async () =>
  new Response(null, { status: 502, headers: { 'x-crowbar-proxy': 'host-unreachable' } })

afterEach(() => {
  resetHostWorld()
  delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
  vi.unstubAllGlobals()
})

describe('followChatHosts', () => {
  it('recalls which host holds a chat and finds that host unreachable', async () => {
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = { invoke: async () => {} }
    vi.stubGlobal('fetch', vi.fn(unreachable))
    const earlier = await followChatHosts()
    putEntities('chat', [chatEntity({ id: 'c1', workspaceId: 'w1' })], 'host-1')
    await vi.waitFor(async () =>
      expect(await (await getDB()).getAll('host-placements')).toHaveLength(1),
    )
    earlier()
    resetEntities()

    const stop = await followChatHosts()
    pairRemoteHost('host-1')

    expect(persistedHostOf('chat', 'c1')).toBe('host-1')
    await vi.waitFor(() => expect(hostStatusOf('host-1')).toBe('down'))
    stop()
  })
})
