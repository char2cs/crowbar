import { afterEach, describe, expect, it, vi } from 'vitest'
import { postToShell, receiveShellSnapshots } from '@/lib/bridge/shell-page-bridge'

type ShellWindow = Window & { webkit?: unknown; [receiver: string]: unknown }
const shell = () => window as unknown as ShellWindow

function installHandlers() {
  const handlers = {
    sidebar: { postMessage: vi.fn() },
    settings: { postMessage: vi.fn() },
    files: { postMessage: vi.fn() },
  }
  shell().webkit = { messageHandlers: handlers }
  return handlers
}

afterEach(() => {
  delete shell().webkit
  delete shell().__crowbarSidebar
  delete shell().__crowbarFiles
})

describe('postToShell', () => {
  it.each([
    ['sidebar', 'sidebar', { type: 'selectRow', id: 'a' }],
    ['agents', 'settings', { type: 'toggleProvider', id: 'p', enabled: true }],
    ['tab', 'settings', { type: 'openSettings' }],
    ['files', 'files', { type: 'toggleDir', path: '/a' }],
  ] as const)('sends a %s intent to the %s handler', (channel, handler, intent) => {
    const handlers = installHandlers()
    postToShell(channel, intent)
    expect(handlers[handler].postMessage).toHaveBeenCalledExactlyOnceWith(intent)
  })

  it('does nothing outside the shell', () => {
    expect(() => postToShell('sidebar', { type: 'openSettings' })).not.toThrow()
  })
})

describe('receiveShellSnapshots', () => {
  it.each([
    ['sidebar', 'sidebar', '__crowbarSidebar', 'sidebarReady'],
    ['files', 'files', '__crowbarFiles', 'filesReady'],
  ] as const)(
    'announces %s readiness and delivers snapshots',
    (channel, handler, receiver, ready) => {
      const handlers = installHandlers()
      const onSnapshot = vi.fn()
      receiveShellSnapshots(channel, onSnapshot)
      ;(shell()[receiver] as (snapshot: unknown) => void)({ rows: 1 })
      expect(handlers[handler].postMessage).toHaveBeenCalledExactlyOnceWith({ type: ready })
      expect(onSnapshot).toHaveBeenCalledExactlyOnceWith({ rows: 1 })
    },
  )

  it('stops receiving once disposed, leaving a newer receiver alone', () => {
    const stop = receiveShellSnapshots('sidebar', vi.fn())
    const newer = vi.fn()
    shell().__crowbarSidebar = newer
    stop()
    expect(shell().__crowbarSidebar).toBe(newer)
    const own = receiveShellSnapshots('sidebar', vi.fn())
    own()
    expect(shell().__crowbarSidebar).toBeUndefined()
  })
})
