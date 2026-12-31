const MACOS = 'macos'
const WINDOWS = 'windows'
const LINUX = 'linux'
const IOS = 'ios'

type Platform = typeof MACOS | typeof WINDOWS | typeof LINUX | typeof IOS

const NODE_PLATFORMS: Record<string, Platform> = {
  darwin: MACOS,
  win32: WINDOWS,
  linux: LINUX,
}

function detectNodePlatform(): Platform {
  const nodePlatform = globalThis.process?.platform
  return (nodePlatform && NODE_PLATFORMS[nodePlatform]) || MACOS
}

function detectWebviewPlatform(): Platform {
  const ua = globalThis.navigator?.userAgent ?? ''
  if (/iPhone|iPad|iPod/i.test(ua)) return IOS
  if (/Macintosh/i.test(ua) && (navigator.maxTouchPoints ?? 0) > 1) return IOS
  if (/Windows/i.test(ua)) return WINDOWS
  if (/Linux/i.test(ua)) return LINUX
  return MACOS
}

function detectPlatform(): Platform {
  return 'window' in globalThis ? detectWebviewPlatform() : detectNodePlatform()
}

export const currentPlatform: Platform = detectPlatform()

export function isPhone(): boolean {
  return detectPlatform() === IOS
}

export const IS_MAC: boolean = currentPlatform === MACOS
export const IS_LINUX: boolean = currentPlatform === LINUX
export const IS_WINDOWS: boolean = currentPlatform === WINDOWS
export const APPLE_KEYBOARD: boolean = IS_MAC || currentPlatform === IOS

export function normalizeKey(key: string): string {
  if (APPLE_KEYBOARD) return key
  return key.replace(/\bcmd\b/gi, 'ctrl')
}
