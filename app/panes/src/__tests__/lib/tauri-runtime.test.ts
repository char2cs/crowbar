import { afterEach, describe, expect, it, vi } from 'vitest'

const IPHONE =
  'Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148'
const MAC =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)'

const invoke = vi.fn(async () => 'result')

async function loadRuntime(userAgent: string, internals?: object) {
  invoke.mockClear()
  vi.stubGlobal('navigator', { userAgent, maxTouchPoints: 0 })
  if (internals) vi.stubGlobal('__TAURI_INTERNALS__', internals)
  vi.resetModules()
  return import('@/lib/tauri-runtime')
}

describe('the Tauri runtime', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.resetModules()
  })

  it.each([
    ['the desktop app', MAC, true, true, true],
    ['the phone app', IPHONE, true, true, false],
    ['a browser', MAC, false, false, false],
  ])('detects %s', async (_name, userAgent, tauri, isTauri, isDesktop) => {
    const runtime = await loadRuntime(userAgent, tauri ? { invoke } : undefined)
    expect(runtime.isTauri()).toBe(isTauri)
    expect(runtime.isDesktopApp()).toBe(isDesktop)
  })

  it('invokes a command with its arguments inside Tauri', async () => {
    const runtime = await loadRuntime(MAC, { invoke })
    await expect(runtime.tauriInvoke('cmd', { a: 1 })).resolves.toBe('result')
    expect(invoke).toHaveBeenCalledWith('cmd', { a: 1 })
  })

  it('refuses to invoke outside Tauri', async () => {
    const runtime = await loadRuntime(MAC)
    await expect(runtime.tauriInvoke('cmd')).rejects.toThrow('outside Tauri: cmd')
  })
})
