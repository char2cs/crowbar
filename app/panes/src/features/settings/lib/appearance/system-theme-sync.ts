import { hasWindow } from '@/features/settings/lib/shell/browser-environment'
import { DARK_SCHEME_QUERY, SYSTEM } from '@/features/settings/lib/appearance/system-theme'
import type { ThemeMode } from '@/features/settings/types/state/theme-mode'

export class SystemThemeSync {
  private removeListener: (() => void) | null = null

  sync(themeMode: ThemeMode, onSystemChange: () => void): void {
    if (!hasWindow() || !window.matchMedia) return
    this.stop()
    if (themeMode !== SYSTEM) return
    const mediaQuery = window.matchMedia(DARK_SCHEME_QUERY)
    mediaQuery.addEventListener('change', onSystemChange)
    this.removeListener = () => mediaQuery.removeEventListener('change', onSystemChange)
  }

  private stop(): void {
    this.removeListener?.()
    this.removeListener = null
  }
}
