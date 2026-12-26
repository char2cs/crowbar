import { hasWindow } from '@/features/settings/lib/shell/browser-environment'

export const LIGHT = 'light'
export const DARK = 'dark'
export const SYSTEM = 'system'

export const DARK_SCHEME_QUERY = '(prefers-color-scheme: dark)'

export function getSystemThemePreference(): typeof LIGHT | typeof DARK {
  if (!hasWindow() || !window.matchMedia) return DARK
  try {
    return window.matchMedia(DARK_SCHEME_QUERY).matches ? DARK : LIGHT
  } catch (error) {
    console.warn('matchMedia not available:', error)
    return DARK
  }
}
