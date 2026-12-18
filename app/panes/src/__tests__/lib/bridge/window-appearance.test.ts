import { afterEach, describe, expect, it, vi } from 'vitest'

const IPHONE =
  'Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148'
const MAC =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)'

async function loadAppearance(userAgent: string) {
  const invoke = vi.fn(async () => undefined)
  vi.stubGlobal('navigator', { userAgent, maxTouchPoints: 0 })
  vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
  vi.resetModules()
  return { invoke, appearance: await import('@/lib/bridge/window-appearance') }
}

describe('setMacOSWindowAppearance', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.resetModules()
  })

  it.each([
    ['dark', MAC, [{ dark: true }]],
    ['light', MAC, [{ dark: false }]],
    ['dark', IPHONE, []],
  ])('with theme %s on %s invokes %j', async (theme, userAgent, invoked) => {
    const { invoke, appearance } = await loadAppearance(userAgent)
    await appearance.setMacOSWindowAppearance(theme)
    expect(invoke.mock.calls.map((call: unknown[]) => call[1])).toEqual(invoked)
  })
})
