import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'
import type { IconThemeSource } from '@/extensions/icon-themes/icon-theme-source'

class IconThemeRegistry {
  private themes: Map<string, IconThemeDefinition> = new Map()
  private themeSources: Map<string, IconThemeSource> = new Map()
  private listeners: Set<() => void> = new Set()
  private version = 0

  registerTheme(theme: IconThemeDefinition, source?: IconThemeSource) {
    this.themes.set(theme.id, theme)
    this.recordSource(theme.id, source)
    this.notifyListeners()
  }

  private recordSource(themeId: string, source?: IconThemeSource) {
    if (!source) {
      this.themeSources.delete(themeId)
      return
    }
    this.themeSources.set(themeId, source)
  }

  private idsByExtension(extensionId: string): string[] {
    return [...this.themeSources].flatMap(([themeId, source]) =>
      source.extensionId === extensionId ? [themeId] : [],
    )
  }

  unregisterTheme(id: string) {
    this.themes.delete(id)
    this.themeSources.delete(id)
    this.notifyListeners()
  }

  unregisterThemesByExtension(extensionId: string) {
    const themeIds = this.idsByExtension(extensionId)

    for (const themeId of themeIds) {
      this.themes.delete(themeId)
      this.themeSources.delete(themeId)
    }

    if (themeIds.length > 0) {
      this.notifyListeners()
    }
  }

  getThemeSource(id: string): IconThemeSource | undefined {
    return this.themeSources.get(id)
  }

  getThemesByExtension(extensionId: string): IconThemeDefinition[] {
    return this.idsByExtension(extensionId).flatMap((themeId) => this.themes.get(themeId) ?? [])
  }

  clearExtension(extensionId: string) {
    this.unregisterThemesByExtension(extensionId)
  }

  markBundledTheme(id: string) {
    const theme = this.themes.get(id)
    if (!theme) return
    this.themeSources.set(id, { extensionId: 'builtin', isBundled: true })
    this.notifyListeners()
  }

  getTheme(id: string): IconThemeDefinition | undefined {
    return this.themes.get(id)
  }

  getAllThemes(): IconThemeDefinition[] {
    return Array.from(this.themes.values())
  }

  getIconTheme(id: string): IconThemeDefinition | undefined {
    return this.getTheme(id)
  }

  getAllIconThemes(): IconThemeDefinition[] {
    return this.getAllThemes()
  }

  onRegistryChange(callback: () => void): () => void {
    this.listeners.add(callback)
    return () => {
      this.listeners.delete(callback)
    }
  }

  getVersion(): number {
    return this.version
  }

  notifyChanged() {
    this.notifyListeners()
  }

  private notifyListeners() {
    this.version += 1
    for (const listener of this.listeners) {
      listener()
    }
  }
}

export const iconThemeRegistry = new IconThemeRegistry()
