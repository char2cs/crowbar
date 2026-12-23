import { act, render, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import { NativeExtensionsSettingsFeed } from '@/features/settings/components/mobile/native-extensions-settings-feed'
import {
  ExtensionDaemon,
  extensionRecord,
  grantOf,
} from '@/__tests__/__fixtures__/daemon/extension-daemon'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeExtensionsSettings[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativeExtensionsSettings: (s: NativeExtensionsSettings) => chrome.pushed.push(s),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))
const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: api.fetch }))

let daemon: ExtensionDaemon

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  daemon = new ExtensionDaemon()
  api.fetch.mockImplementation(daemon.fetch)
})

const last = () => chrome.pushed.at(-1)!
const git = () => last().extensions[0]
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))

async function feed() {
  render(<NativeExtensionsSettingsFeed hostId="h1" hostName="dockerlab" />)
  await waitFor(() => expect(last().status).toBe('ready'))
}

describe('NativeExtensionsSettingsFeed', () => {
  it('pushes the shown host, asking to review a never-reviewed extension', async () => {
    await feed()

    expect(last()).toMatchObject({ hostId: 'h1', hostName: 'dockerlab' })
    expect(git()).toMatchObject({ name: 'Git', needsReview: true, enabled: false })
    expect(daemon.reads).toContain('h1 /v1/extensions')
  })

  it.each([
    [
      { type: 'setExtensionEnabled', id: 'git', enabled: true },
      { path: '/v1/extensions/git/enable', method: 'POST' },
      { enabled: true },
    ],
    [
      { type: 'approveGrant', extension: 'git', capability: 'process:git' },
      { path: '/v1/permissions', method: 'POST', body: { extension: 'git', grant: 'process:git' } },
      { permissions: [{ status: 'Approved', approved: true }] },
    ],
  ])('posts %o and shows it at once, then reads again', async (intent, write, shown) => {
    await feed()

    send(intent as NativeChromeIntent)

    expect(git()).toMatchObject(shown)
    expect(daemon.writes).toEqual([expect.objectContaining({ ...write, hostId: 'h1' })])
    const reads = daemon.reads.length
    await act(async () => daemon.held[0].resolve())
    await waitFor(() => expect(daemon.reads.length).toBeGreaterThan(reads))
  })

  it('accepts a waiting update and writes a setting of the shown Space', async () => {
    const declared = { key: 'git.x', section: 'S', title: 'T', description: '', type: 'boolean' }
    daemon.records = [extensionRecord('git', { stagedVersion: '2', staged: { version: '2' } })]
    daemon.names = [
      { id: 'git', name: 'Git', settings: [{ ...declared, default: false, scope: 'space' }] },
    ]
    render(<NativeExtensionsSettingsFeed hostId="h1" hostName="dockerlab" spaceId="s1" />)
    await waitFor(() => expect(last().status).toBe('ready'))
    const [shown] = git().settings

    send({ type: 'acceptUpdate', id: 'git' })
    send({
      type: 'setExtensionSetting',
      extension: 'git',
      key: shown.key,
      space: shown.space,
      value: true,
    })

    expect(git().update).toBeUndefined()
    expect(git().settings[0]).toMatchObject({ value: true, changed: true })
    expect(daemon.writes).toEqual([
      expect.objectContaining({ path: '/v1/extensions/git/accept', method: 'POST' }),
      expect.objectContaining({
        path: '/v1/settings/git.x',
        method: 'PUT',
        body: { value: true, space: 's1' },
      }),
    ])
  })

  it('rolls a refused revoke back and says why', async () => {
    daemon.grants = [grantOf('git', 'process:git', 'approved')]
    daemon.records[0] = { ...daemon.records[0], desired: 'enabled', state: 'running' }
    await feed()

    send({ type: 'revokeGrant', extension: 'git', capability: 'process:git' })
    expect(git().permissions[0].approved).toBe(false)
    await act(async () => daemon.held[0].reject(new Error('no disk')))

    await waitFor(() => expect(git().failure).toBe('no disk'))
    expect(git().permissions[0].approved).toBe(true)
  })
})
