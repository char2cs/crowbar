import {
  cacheFontsForBootstrap,
  cacheThemeForBootstrap,
} from '@/features/settings/lib/appearance/appearance-bootstrap'
import { hasDocument, hasWindow } from '@/features/settings/lib/shell/browser-environment'
import {
  DARK,
  LIGHT,
  SYSTEM,
  getSystemThemePreference,
} from '@/features/settings/lib/appearance/system-theme'
import { SystemThemeSync } from '@/features/settings/lib/appearance/system-theme-sync'
import { setMacOSWindowAppearance } from '@/lib/bridge/window-appearance'
import type { Settings } from '@/features/settings/types/state/settings'
import type { ThemeMode } from '@/features/settings/types/state/theme-mode'

const ALL_THEME_CLASSES = [
  'force-crowbar-light',
  'force-crowbar-dark',
  'force-vitesse-light',
  'force-vitesse-dark',
]

const TYPOGRAPHY_KEYS: ReadonlyArray<keyof Settings> = [
  'fontFamily',
  'uiFontFamily',
  'uiFontSize',
  'markdownFontSize',
  'headingFontFamily',
]

const DARK_CLASS = 'dark'
const WINDOW_TRANSPARENCY_ATTRIBUTE = 'data-window-transparency'

const systemThemeSync = new SystemThemeSync()

type ThemeRegistry = typeof import('@/extensions/themes/theme-registry').themeRegistry

function applyFallbackTheme(theme: string) {
  const root = document.documentElement
  ALL_THEME_CLASSES.forEach((cls) => root.classList.remove(cls))
  root.classList.add(`force-${theme}`)
  root.classList.toggle(DARK_CLASS, !theme.includes(LIGHT))
}

function applyWindowTransparency(settings: Pick<Settings, 'windowTransparency'>) {
  if (!hasDocument()) return
  const state = settings.windowTransparency ? 'enabled' : 'disabled'
  document.documentElement.setAttribute(WINDOW_TRANSPARENCY_ATTRIBUTE, state)
}

function applyThemeMode(themeMode: ThemeMode) {
  if (!hasDocument()) return
  const isDark = themeMode === SYSTEM ? getSystemThemePreference() === DARK : themeMode === DARK
  document.documentElement.classList.toggle(DARK_CLASS, isDark)
}

function syncMacOSWindowAppearance(themeType: typeof LIGHT | typeof DARK) {
  void setMacOSWindowAppearance(themeType).catch((error) => {
    console.warn('Failed to sync macOS window appearance', error)
  })
}

function syncAppliedTheme(registry: ThemeRegistry, theme: string) {
  registry.applyTheme(theme)
  const appliedTheme = registry.getActiveTheme()
  if (appliedTheme) {
    cacheThemeForBootstrap(appliedTheme)
    syncMacOSWindowAppearance(appliedTheme.isDark ? DARK : LIGHT)
    return
  }

  const isDark = !theme.includes(LIGHT)
  document.documentElement.classList.toggle(DARK_CLASS, isDark)
  syncMacOSWindowAppearance(isDark ? DARK : LIGHT)
}

async function applyThemeViaRegistry(theme: string) {
  const { themeRegistry } = await import('@/extensions/themes/theme-registry')
  if (!themeRegistry.isRegistryReady()) {
    themeRegistry.onReady(() => syncAppliedTheme(themeRegistry, theme))
    return
  }
  syncAppliedTheme(themeRegistry, theme)
}

async function applyTheme(theme: string) {
  if (!hasWindow()) return
  try {
    await applyThemeViaRegistry(theme)
  } catch (error) {
    console.error('Failed to apply theme via registry:', error)
    applyFallbackTheme(theme)
  }
}

function syncThemeWithSystem(settings: Pick<Settings, 'theme' | 'themeMode'>) {
  const reapplyForSystem = () => {
    applyThemeMode(SYSTEM)
    void applyTheme(settings.theme)
  }
  systemThemeSync.sync(settings.themeMode, reapplyForSystem)
}

export function applyTypographySettings(
  settings: Pick<
    Settings,
    'fontFamily' | 'uiFontFamily' | 'uiFontSize' | 'markdownFontSize' | 'headingFontFamily'
  >,
) {
  cacheFontsForBootstrap({
    editorFontFamily: settings.fontFamily,
    uiFontFamily: settings.uiFontFamily,
    uiFontSize: settings.uiFontSize,
    markdownFontSize: settings.markdownFontSize,
    headingFontFamily: settings.headingFontFamily,
  })
}

export function applySettingsSideEffects(settings: Settings) {
  applyTypographySettings(settings)
  applyWindowTransparency(settings)
  applyThemeMode(settings.themeMode)
  void applyTheme(settings.theme)
  syncThemeWithSystem(settings)
}

function applyThemeChange(settings: Settings) {
  void applyTheme(settings.theme)
  applyThemeMode(settings.themeMode)
}

function applyThemeModeChange(settings: Settings) {
  applyThemeMode(settings.themeMode)
  syncThemeWithSystem(settings)
  void applyTheme(settings.theme)
}

export function applySettingSideEffect<K extends keyof Settings>(
  key: K,
  value: Settings[K],
  getSettings: () => Settings,
) {
  if (key === 'theme') applyThemeChange(getSettings())
  if (key === 'themeMode') applyThemeModeChange(getSettings())
  if (TYPOGRAPHY_KEYS.includes(key)) applyTypographySettings(getSettings())
  if (key === 'windowTransparency')
    applyWindowTransparency({ windowTransparency: value as boolean })
}
