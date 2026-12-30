import { afterEach, describe, expect, it, vi } from 'vitest'

import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { wsUrl } from '@/lib/ws/socket/url'
import { useHostConfigStore } from '@/features/hosts/host-config-store'

afterEach(() => {
  vi.unstubAllEnvs()
  useHostConfigStore.setState({ hosts: [] })
  leaveShell()
})

describe('wsUrl', () => {
  it.each([
    ['http://127.0.0.1:3737', 'ws://127.0.0.1:3737/v1/ws/git?wsId=ws-1'],
    ['https://example.test', 'wss://example.test/v1/ws/git?wsId=ws-1'],
  ])('resolves a relative path against the %s VITE_API_URL with a socket scheme', (api, url) => {
    vi.stubEnv('VITE_API_URL', api)
    expect(wsUrl('/v1/ws/git?wsId=ws-1')).toBe(url)
  })

  it('passes through an already-absolute ws url', () => {
    expect(wsUrl('ws://localhost:9999/v1/ws/git')).toBe('ws://localhost:9999/v1/ws/git')
  })

  it('falls back to window.location.origin when no base is set', () => {
    vi.stubEnv('VITE_API_URL', '')
    const result = wsUrl('/v1/ws/workspaces')
    expect(result).toMatch(/^wss?:\/\//)
    expect(result.endsWith('/v1/ws/workspaces')).toBe(true)
  })

  it('defaults hostId to "local"', () => {
    vi.stubEnv('VITE_API_URL', 'http://127.0.0.1:3737')
    expect(wsUrl('/v1/ws/git?wsId=ws-1', 'local')).toBe(wsUrl('/v1/ws/git?wsId=ws-1'))
  })

  it('throws for a remote hostId outside the shell', () => {
    expect(() => wsUrl('/v1/ws/git', 'h1')).toThrow(/desktop app/)
  })

  it('resolves a remote hostId to a crowbar://<hostId> base in the shell', () => {
    enterShell()
    useHostConfigStore.getState().addHost({
      id: 'h1',
      name: 'Box',
      endpoint: 'box.local:9443',
      pairedFingerprint: 'ff',
      clientId: 'c1',
    })
    expect(wsUrl('/v1/ws/git?wsId=x', 'h1')).toBe('crowbar://h1/v1/ws/git?wsId=x')
  })
})
