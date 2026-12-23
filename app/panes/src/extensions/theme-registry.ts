import type { ThemeDefinition } from '@/extensions/theme-definition'
import { appearanceCache } from '@/extensions/appearance-cache'

const DARK = 'dark'
const LIGHT = 'light'

const BUILTIN_THEMES: ThemeDefinition[] = [
  {
    id: 'crowbar',
    name: 'Crowbar',
    isDark: true,
    type: DARK,
    category: 'Dark',
  },
  {
    id: 'frosted',
    name: 'Frosted',
    isDark: true,
    type: DARK,
    category: 'Dark',
  },
]

class ThemeRegistry {
  private themes: Map<string, ThemeDefinition> = new Map(
    BUILTIN_THEMES.map((theme) => [theme.id, theme]),
  )
  private activeThemeId: string | null = null
  private listeners: Set<() => void> = new Set()

  getTheme(id: string): ThemeDefinition | undefined {
    return this.themes.get(id)
  }

  getAllThemes(): ThemeDefinition[] {
    return Array.from(this.themes.values())
  }

  getActiveTheme(): ThemeDefinition | null {
    if (!this.activeThemeId) return null
    return this.themes.get(this.activeThemeId) ?? null
  }

  registerTheme(theme: ThemeDefinition): void {
    this.themes.set(theme.id, theme)
    this.notifyListeners()
  }

  applyTheme(themeId: string): void {
    const known = this.themes.get(themeId)
    const resolvedId = known ? themeId : 'crowbar'

    this.activeThemeId = resolvedId

    const isDark =
      typeof document !== 'undefined'
        ? document.documentElement.classList.contains(DARK)
        : !themeId.includes(LIGHT)

    const resolved = known ?? this.themes.get(resolvedId)
    if (resolved) {
      this.themes.set(resolvedId, { ...resolved, isDark })
    }

    appearanceCache().adopt({ themeId: resolvedId, themeType: isDark ? DARK : LIGHT })
    this.notifyListeners()
  }

  onThemeChange(callback: () => void): () => void {
    this.listeners.add(callback)
    return () => this.listeners.delete(callback)
  }

  onRegistryChange(callback: () => void): () => void {
    return this.onThemeChange(callback)
  }

  isRegistryReady(): boolean {
    return true
  }

  onReady(cb: () => void): void {
    cb()
  }

  private notifyListeners(): void {
    for (const listener of this.listeners) {
      listener()
    }
  }
}

export const themeRegistry = new ThemeRegistry()
