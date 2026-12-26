import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest'

async function loadPolyfill(apiUrl: string | undefined) {
  vi.stubEnv('VITE_API_URL', apiUrl)
  vi.resetModules()
  Reflect.deleteProperty(window, '__CROWBAR__')
  await import('@/lib/transport/polyfill')
}

describe('window.__CROWBAR__ polyfill', () => {
  beforeEach(async () => {
    await loadPolyfill(undefined)
  })

  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it.each([
    ['sets mode to local', undefined, 'mode', 'local'],
    ['sets endpoint from env', 'http://daemon.test:9000', 'endpoint', 'http://daemon.test:9000'],
    [
      'falls back to the default endpoint when env is unset',
      undefined,
      'endpoint',
      'http://localhost:7457',
    ],
  ] as const)('%s', async (_name, apiUrl, field, expected) => {
    await loadPolyfill(apiUrl)
    expect(window.__CROWBAR__[field]).toBe(expected)
  })

  it('on() returns an unlisten function', () => {
    const unlisten = window.__CROWBAR__.on('test:event', () => {})
    expect(typeof unlisten).toBe('function')
    unlisten()
  })

  it('emit() calls registered handlers', () => {
    const handler = vi.fn()
    const unlisten = window.__CROWBAR__.on('test:ping', handler)
    window.__CROWBAR__.emit('test:ping', { value: 42 })
    expect(handler).toHaveBeenCalledWith({ value: 42 })
    unlisten()
  })

  it('unlisten removes the handler', () => {
    const handler = vi.fn()
    const unlisten = window.__CROWBAR__.on('test:remove', handler)
    unlisten()
    window.__CROWBAR__.emit('test:remove', {})
    expect(handler).not.toHaveBeenCalled()
  })
})
