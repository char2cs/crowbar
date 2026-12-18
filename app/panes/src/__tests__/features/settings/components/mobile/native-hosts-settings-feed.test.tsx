import { act, render, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeHostsSettings } from '@/features/window/native-chrome/types/screen/native-hosts-settings'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import type { Host } from '@/features/hosts/types/host'
const chrome = vi.hoisted(() => ({
  pushed: [] as NativeHostsSettings[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
  confirm: vi.fn(async (): Promise<boolean> => false),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  hasNativeChrome: () => true,
  nativeConfirm: chrome.confirm,
  setNativeHostsSettings: (s: NativeHostsSettings) => chrome.pushed.push(s),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))

const { NativeHostsSettingsFeed } =
  await import('@/features/settings/components/mobile/native-hosts-settings-feed')

const host = { id: 'h1', name: 'dockerlab', endpoint: 'https://lab:7777', clientId: 'c1' } as Host
const last = () => chrome.pushed.at(-1)!
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  chrome.confirm.mockClear()
  useHostConfigStore.setState({ hosts: [host] })
  useUIState.setState({ isSettingsOpen: true })
})

describe('NativeHostsSettingsFeed', () => {
  it('pushes every paired host with its endpoint and status', () => {
    render(<NativeHostsSettingsFeed shownHost={null} />)
    expect(last().hosts).toEqual([
      { id: 'h1', name: 'dockerlab', endpoint: 'https://lab:7777', state: expect.any(String) },
    ])
    expect(last().revoking).toEqual([])
    expect(last().shownHost).toBeNull()
  })

  it.each([['h1'], [null]])('says which host the chat list shows: %s', (shown) => {
    render(<NativeHostsSettingsFeed shownHost={shown} />)
    expect(last().shownHost).toBe(shown)
  })

  it('asks natively before revoking, and keeps the host on no', async () => {
    render(<NativeHostsSettingsFeed shownHost={null} />)
    send({ type: 'revokeHost', id: 'h1' })
    await waitFor(() =>
      expect(chrome.confirm).toHaveBeenCalledWith(
        expect.objectContaining({ title: 'Revoke dockerlab?', destructive: true }),
      ),
    )
    await waitFor(() => expect(last().revoking).toEqual([]))
    expect(useHostConfigStore.getState().hosts).toEqual([host])
  })
})
