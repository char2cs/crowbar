import { useEffect } from 'react'
import { useThemeVersion } from '@/features/editor/palette/use-theme-version'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const opaque = (css: string) =>
  css.replace(/^rgba\(([^,]+,[^,]+,[^,]+),[^)]*\)$/, 'rgb($1)').replace(/\s*\/\s*[\d.]+%?\)$/, ')')

function themeColorMeta() {
  const existing = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
  if (existing) return existing
  const created = document.createElement('meta')
  created.name = 'theme-color'
  document.head.append(created)
  return created
}

export function useSurfaceThemeColor() {
  const themeVersion = useThemeVersion()
  const theme = useSettingsStore((s) => s.settings.theme)
  useEffect(() => {
    themeColorMeta().content = opaque(getComputedStyle(document.body).backgroundColor)
  }, [themeVersion, theme])
}
