import { act, render, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/screen/settings/native-agents-settings'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeAgentsSettings[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
  confirm: vi.fn(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  hasNativeChrome: () => true,
  nativeConfirm: chrome.confirm,
  setNativeAgentsSettings: (s: NativeAgentsSettings) => chrome.pushed.push(s),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))
const api = vi.hoisted(() => ({
  list: vi.fn(),
  put: vi.fn(),
  getLevel: vi.fn(),
  putLevel: vi.fn(),
  reports: vi.fn(),
  remove: vi.fn(),
}))
vi.mock('@/features/agent/api/provider/agent-providers-api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/provider/agent-providers-api')>()),
  listGlobalProviders: api.list,
  updateProviderPreferences: api.put,
  getDefaultPermissionLevel: api.getLevel,
  updateDefaultPermissionLevel: api.putLevel,
  getDescriptorReports: api.reports,
  removeDescriptor: api.remove,
}))

const { NativeAgentsSettingsFeed } =
  await import('@/features/settings/components/mobile/native-agents-settings-feed')

const agent = (id: string, enabled = true): AgentProvider =>
  ({ id, displayName: id, icon: id, connected: true, enabled, mcpEnabled: true }) as AgentProvider
const last = () => chrome.pushed.at(-1)!
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  Object.values(api).forEach((fn) => fn.mockReset())
  api.list.mockResolvedValue([agent('claude'), agent('codex')])
  api.getLevel.mockResolvedValue('trusted')
  api.putLevel.mockImplementation(async (level: string) => level)
  api.reports.mockResolvedValue([])
  chrome.confirm.mockReset().mockResolvedValue(true)
  useHostConfigStore.setState({
    hosts: [{ id: 'h1', name: 'dockerlab' } as never],
  })
  useAgentProvidersStore.setState({ remote: {} })
})

describe('NativeAgentsSettingsFeed', () => {
  it("pushes the host's agents and default level, read from that host", async () => {
    render(<NativeAgentsSettingsFeed hostId="h1" hostName="dockerlab" />)
    await waitFor(() => expect(last().status).toBe('ready'))
    expect(api.list).toHaveBeenCalledWith('h1')
    expect(api.getLevel).toHaveBeenCalledWith('h1')
    expect(last()).toMatchObject({
      hostId: 'h1',
      hostName: 'dockerlab',
      permissionLevel: 'trusted',
    })
    expect(last().providers.map((p) => p.id)).toEqual(['claude', 'codex'])
  })

  it("writes the page's edits to that host, and pushes the result", async () => {
    render(<NativeAgentsSettingsFeed hostId="h1" hostName="dockerlab" />)
    await waitFor(() => expect(last().status).toBe('ready'))
    api.put.mockResolvedValueOnce([agent('codex'), agent('claude', false)])

    send({ type: 'reorderProviders', ids: ['codex', 'claude'] })
    expect(api.put).toHaveBeenCalledWith(
      [expect.objectContaining({ id: 'codex' }), expect.objectContaining({ id: 'claude' })],
      'h1',
    )
    await waitFor(() => expect(last().providers.map((p) => p.id)).toEqual(['codex', 'claude']))

    send({ type: 'setDefaultPermission', level: 'full-auto' })
    expect(api.putLevel).toHaveBeenCalledWith('full-auto', 'h1')
    expect(last().permissionLevel).toBe('full-auto')
  })
})

describe('NativeAgentsSettingsFeed removal', () => {
  const blocked = {
    id: 'broken',
    custom: true,
    findings: [{ rule: 'r', severity: 'error', path: '', line: 0, message: 'bad' }],
  }

  beforeEach(() => {
    api.reports.mockResolvedValue([blocked, { id: 'shipped', findings: blocked.findings }])
    api.remove.mockImplementation(async () => {
      api.list.mockResolvedValue([agent('claude')])
      api.reports.mockResolvedValue([])
    })
  })

  async function mountFeed() {
    render(<NativeAgentsSettingsFeed hostId="h1" hostName="dockerlab" />)
    await waitFor(() => expect(last().providers).toHaveLength(2))
    await waitFor(() => expect(last().blockedDescriptors.map((d) => d.id)).toEqual(['broken']))
    expect(api.reports).toHaveBeenCalledWith('h1')
  }

  const remove = (id: string) =>
    act(async () =>
      chrome.listeners.forEach((listener) => listener({ type: 'removeProvider', id })),
    )

  it('confirms natively naming the host, then deletes and reads the host again', async () => {
    await mountFeed()

    await remove('codex')

    expect(chrome.confirm).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'Remove codex?',
        message: expect.stringContaining('deleted from dockerlab.'),
        confirmLabel: 'Remove',
        destructive: true,
      }),
    )
    expect(api.remove).toHaveBeenCalledExactlyOnceWith('codex', 'h1')
    await waitFor(() => expect(last().providers.map((p) => p.id)).toEqual(['claude']))
    await waitFor(() => expect(last().blockedDescriptors).toEqual([]))
  })

  it('removes a blocked descriptor that no provider row names', async () => {
    await mountFeed()

    await remove('broken')

    expect(chrome.confirm).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Remove broken?' }),
    )
    expect(api.remove).toHaveBeenCalledExactlyOnceWith('broken', 'h1')
  })

  it('deletes nothing when the question is declined', async () => {
    chrome.confirm.mockResolvedValue(false)
    await mountFeed()

    await remove('codex')

    expect(api.remove).not.toHaveBeenCalled()
  })

  it('hands the daemon’s refusal to the settings page', async () => {
    api.remove.mockRejectedValue(new ApiError('This agent has running chats.', 409, 'conflict'))
    await mountFeed()

    await remove('codex')

    await waitFor(() => expect(last().refusal).toBe('This agent has running chats.'))
    expect(last().providers).toHaveLength(2)
  })

  describe('when the host changes under a mounted feed', () => {
    const other = <NativeAgentsSettingsFeed hostId="h2" hostName="buildbox" />

    async function mountOnFirstHost() {
      useHostConfigStore.setState({
        hosts: [{ id: 'h1', name: 'dockerlab' } as never, { id: 'h2', name: 'buildbox' } as never],
      })
      const view = render(<NativeAgentsSettingsFeed hostId="h1" hostName="dockerlab" />)
      await waitFor(() => expect(last().providers).toHaveLength(2))
      await waitFor(() => expect(last().blockedDescriptors).toHaveLength(1))
      return view
    }

    const shownForSecond = () => chrome.pushed.filter((s) => s.hostId === 'h2')

    it('lists none of the first host’s blocked agents while the second is still reading', async () => {
      const view = await mountOnFirstHost()
      api.reports.mockReturnValue(new Promise(() => {}))

      await act(async () => view.rerender(other))

      expect(shownForSecond().length).toBeGreaterThan(0)
      expect(shownForSecond().flatMap((s) => s.blockedDescriptors)).toEqual([])
    })

    it('lists none of them when the second host cannot be read', async () => {
      const view = await mountOnFirstHost()
      api.reports.mockRejectedValue(new Error('down'))

      await act(async () => view.rerender(other))

      expect(api.reports).toHaveBeenLastCalledWith('h2')
      expect(shownForSecond().flatMap((s) => s.blockedDescriptors)).toEqual([])
    })

    it('does not show the first host’s refusal for the second', async () => {
      api.remove.mockRejectedValue(new ApiError('This agent has running chats.', 409, 'conflict'))
      const view = await mountOnFirstHost()
      await remove('codex')
      await waitFor(() => expect(last().refusal).toBe('This agent has running chats.'))

      await act(async () => view.rerender(other))

      expect(shownForSecond().map((s) => s.refusal)).not.toContain('This agent has running chats.')
      expect(last().refusal).toBeNull()
    })

    it('deletes on the host the confirm named, even if the host changed meanwhile', async () => {
      let accept!: (confirmed: boolean) => void
      chrome.confirm.mockReturnValue(new Promise<boolean>((resolve) => (accept = resolve)))
      const view = await mountOnFirstHost()
      await remove('codex')

      await act(async () => view.rerender(other))
      await act(async () => accept(true))

      expect(chrome.confirm).toHaveBeenCalledWith(
        expect.objectContaining({ message: expect.stringContaining('dockerlab') }),
      )
      expect(api.remove).toHaveBeenCalledExactlyOnceWith('codex', 'h1')
    })
  })
})
