import { afterEach, describe, expect, it, vi } from 'vitest'

const IPHONE =
  'Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148'
const MAC =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)'

const invoke = vi.fn(async () => 'result')

const withTauri = () => vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
const withoutTauri = () => undefined

async function loadRuntime(userAgent: string) {
  invoke.mockClear()
  vi.stubGlobal('navigator', { userAgent, maxTouchPoints: 0 })
  vi.resetModules()
  return import('@/lib/native/tauri-runtime')
}

describe('the Tauri runtime', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.resetModules()
  })

  it.each([
    ['the desktop app', MAC, withTauri, true, true],
    ['the phone app', IPHONE, withTauri, true, false],
    ['a browser', MAC, withoutTauri, false, false],
  ])('detects %s', async (_name, userAgent, install, isTauri, isDesktop) => {
    install()
    const runtime = await loadRuntime(userAgent)
    expect(runtime.isTauri()).toBe(isTauri)
    expect(runtime.isDesktopApp()).toBe(isDesktop)
  })

  it('invokes a command with its arguments inside Tauri', async () => {
    withTauri()
    const runtime = await loadRuntime(MAC)
    await expect(runtime.tauriInvoke('cmd', { a: 1 })).resolves.toBe('result')
    expect(invoke).toHaveBeenCalledWith('cmd', { a: 1 })
  })

  it('refuses to invoke outside Tauri', async () => {
    const runtime = await loadRuntime(MAC)
    await expect(runtime.tauriInvoke('cmd')).rejects.toThrow('outside Tauri: cmd')
  })
})
