import { afterEach, describe, expect, it, vi } from 'vitest'

async function loadWithUserAgent(userAgent: string, maxTouchPoints = 0) {
  vi.stubGlobal('navigator', { userAgent, maxTouchPoints })
  vi.resetModules()
  return import('@/lib/shell/platform')
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.resetModules()
})

const WINDOWS_UA =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko)'
const LINUX_UA = 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/605.1.15 (KHTML, like Gecko)'
const MAC_UA =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko)'
const IPHONE_UA =
  'Mozilla/5.0 (iPhone; CPU iPhone OS 26_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148'

describe('detectPlatform', () => {
  it.each([
    ['Windows', WINDOWS_UA, 0, 'windows', false, true],
    ['Linux', LINUX_UA, 0, 'linux', false, false],
    ['Windows with a touch screen', WINDOWS_UA, 10, 'windows', false, true],
    ['a Macintosh', MAC_UA, 0, 'macos', true, false],
    ['an unrecognized agent', 'SomeUnknownAgent/1.0', 0, 'macos', true, false],
    ['an iPhone, which is not macOS', IPHONE_UA, 0, 'ios', false, false],
    ['iPadOS, a Macintosh agent with touch', MAC_UA, 5, 'ios', false, false],
  ])(
    'detects %s from the user agent',
    async (_name, agent, touchPoints, platform, isMac, isWindows) => {
      const loaded = await loadWithUserAgent(agent, touchPoints)
      expect(loaded.isPhone()).toBe(platform === 'ios')
      expect(loaded.currentPlatform).toBe(platform)
      expect(loaded.IS_MAC).toBe(isMac)
      expect(loaded.IS_WINDOWS).toBe(isWindows)
    },
  )
})

describe('normalizeKey', () => {
  it.each([
    ['macOS', MAC_UA, 'cmd+s'],
    ['iOS, which keys like a Mac', IPHONE_UA, 'cmd+s'],
    ['Linux', LINUX_UA, 'ctrl+s'],
  ])('on %s turns cmd+s into %s', async (_name, agent, expected) => {
    const { normalizeKey } = await loadWithUserAgent(agent)
    expect(normalizeKey('cmd+s')).toBe(expected)
  })
})
