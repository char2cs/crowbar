import { afterEach, describe, expect, it, vi } from 'vitest'
import { followChatHosts } from '@/entries/chat-pane/follow-chat-hosts'
import { persistedHostOf } from '@/features/hosts/lib/placement/host-placements'
import { hostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { getHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { fillPane } from '@/features/panes/lib/view/view-ops'
import { initialViewState } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getDB } from '@/lib/persistence/idb/idb'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  chatEntity,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const unreachable = async () =>
  new Response(null, { status: 502, headers: { 'x-crowbar-proxy': 'host-unreachable' } })

const showChat = (chatId: string) =>
  windowPaneStore.setState((state) => {
    Object.assign(state, initialViewState())
    fillPane(state, ROOT_PANE_ID, { chatId, runnerId: null, projectId: '' })
    return state
  })

afterEach(() => {
  windowPaneStore.setState(initialViewState())
  resetHostWorld()
  delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
  vi.unstubAllGlobals()
})

describe('followChatHosts', () => {
  it('recalls which host holds the shown chat and probes that host alone', async () => {
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = { invoke: async () => {} }
    const fetchMock = vi.fn(unreachable)
    vi.stubGlobal('fetch', fetchMock)
    const earlier = await followChatHosts()
    putEntities('chat', [chatEntity({ id: 'c1', workspaceId: 'w1' })], 'host-1')
    await vi.waitFor(async () =>
      expect(await (await getDB()).getAll('host-placements')).toHaveLength(1),
    )
    earlier()
    resetEntities()

    const stop = await followChatHosts()
    showChat('c1')
    pairRemoteHost('host-1')
    pairRemoteHost('host-2')

    expect(persistedHostOf('thread', 'c1')).toBe('host-1')
    await vi.waitFor(() => expect(hostStatusOf('host-1')).toBe('down'))
    expect(getHostRuntime('host-2')).toBeUndefined()
    expect(fetchMock.mock.calls.filter((call) => String(call).includes('host-2'))).toEqual([])
    stop()
  })
})
