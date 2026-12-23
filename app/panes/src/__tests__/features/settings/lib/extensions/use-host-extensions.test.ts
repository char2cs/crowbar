import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { holdScope, watchScope } from '@/core/stream/stream'
import { useHostExtensions } from '@/features/settings/lib/extensions/use-host-extensions'
import { ExtensionDaemon, grantOf } from '@/__tests__/__fixtures__/daemon/extension-daemon'
import { reconnectStream, streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'

const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: api.fetch }))
const { apiFetch } = await vi.importActual<typeof import('@/lib/api/fetch')>('@/lib/api/fetch')

let daemon: ExtensionDaemon

beforeEach(() => {
  daemon = new ExtensionDaemon()
  api.fetch.mockImplementation(daemon.fetch)
})

const signalChange = () =>
  act(() => {
    streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
    streamDaemon.deliver({ t: 'signal', scope: 'spaces', kind: 'extension.changed', id: 'git' })
  })

async function shown() {
  const hook = renderHook(() => useHostExtensions('local'))
  await waitFor(() => expect(hook.result.current.status).toBe('ready'))
  return hook
}

describe('useHostExtensions', () => {
  it.each([
    ['cannot be read', true, 'failed'],
    ['answers', false, 'ready'],
  ])('reports a daemon that %s', async (_label, down, status) => {
    daemon.down = down
    const hook = renderHook(() => useHostExtensions('local'))
    await waitFor(() => expect(hook.result.current.status).toBe(status))
  })

  it('reads again when the daemon says an extension changed', async () => {
    const hook = await shown()
    daemon.grants = [grantOf('git', 'process:git', 'approved')]

    signalChange()

    await waitFor(() =>
      expect(hook.result.current.extensions[0].permissions[0].approved).toBe(true),
    )
  })

  it('reads once when the host stream is already following', async () => {
    const requested = vi.fn(async (url: string) => {
      const data = url.endsWith('/v1/permissions') ? [] : { extensions: [] }
      return new Response(JSON.stringify({ success: true, data }))
    })
    vi.stubGlobal('fetch', requested)
    api.fetch.mockImplementation(apiFetch)
    const release = holdScope('local', 'spaces')
    reconnectStream()
    const synced = vi.fn()
    const stopWatch = watchScope('local', 'spaces', { synced })
    await waitFor(() => expect(synced).toHaveBeenCalled())
    stopWatch()

    await shown()

    expect(requested).toHaveBeenCalledTimes(3)
    release()
    vi.unstubAllGlobals()
  })

  it('reads again after the stream reconnects', async () => {
    const hook = await shown()
    daemon.grants = [grantOf('git', 'process:git', 'approved')]

    act(() => reconnectStream())

    await waitFor(() =>
      expect(hook.result.current.extensions[0].permissions[0].approved).toBe(true),
    )
  })

  it('keeps a tap that is still being sent over a read made meanwhile', async () => {
    const hook = await shown()
    act(() => hook.result.current.change({ id: 'git', enabled: true }))
    const readsBefore = daemon.reads.length

    signalChange()
    await waitFor(() => expect(daemon.reads.length).toBeGreaterThan(readsBefore))

    expect(hook.result.current.extensions[0].enabled).toBe(true)
    daemon.records[0].desired = 'enabled'
    await act(async () => daemon.held[0].resolve())
    await waitFor(() => expect(hook.result.current.extensions[0].enabled).toBe(true))
  })
})
