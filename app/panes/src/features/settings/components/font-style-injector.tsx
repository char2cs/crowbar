import { atTextScale } from '@/features/settings/lib/appearance/text-scale'
import { useEffect } from 'react'
import {
  DEFAULT_HEADING_FONT_FAMILY,
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'
import { currentPlatform, IS_WINDOWS } from '@/lib/shell/platform'
import { normalizeMarkdownFontSize } from '../lib/appearance/markdown-font-size'
import { getUiFontScale, normalizeUiFontSize } from '../lib/appearance/ui-font-size'

const DEFAULT_MONO_FALLBACK =
  '"Geist Mono Variable", ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace'

const WINDOWS_MONO_FALLBACK =
  '"Geist Mono Variable", Consolas, "Cascadia Mono", "Cascadia Code", "Courier New", ui-monospace, monospace'

const DEFAULT_SANS_FALLBACK =
  'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif'

const WINDOWS_SANS_FALLBACK =
  '"Segoe UI", system-ui, -apple-system, BlinkMacSystemFont, Roboto, "Helvetica Neue", Arial, sans-serif'

const HEADING_FALLBACK = 'Georgia, "Times New Roman", serif'

function stripWrappingQuotes(value: string): string {
  const trimmed = value.trim()
  return trimmed.replace(/^['"]+|['"]+$/g, '')
}

function buildFontVariable(primary: string, fallback: string): string {
  const normalized = stripWrappingQuotes(primary)
  if (!normalized) return fallback

  if (normalized.includes(',')) return `${normalized}, ${fallback}`

  return `"${normalized}", ${fallback}`
}

type FontSettings = Pick<
  Settings,
  'fontFamily' | 'uiFontFamily' | 'uiFontSize' | 'markdownFontSize' | 'headingFontFamily'
>

function requestedFont(configured: string, fallback: string): string {
  return stripWrappingQuotes(configured || '') || fallback
}

function setRootProperty(name: string, value: string): void {
  document.documentElement.style.setProperty(name, value)
}

function applyFontFamilies(settings: FontSettings): void {
  const monoFallback = IS_WINDOWS ? WINDOWS_MONO_FALLBACK : DEFAULT_MONO_FALLBACK
  const sansFallback = IS_WINDOWS ? WINDOWS_SANS_FALLBACK : DEFAULT_SANS_FALLBACK
  const editorFont = requestedFont(settings.fontFamily, DEFAULT_MONO_FONT_FAMILY)
  const uiFont = requestedFont(settings.uiFontFamily, DEFAULT_UI_FONT_FAMILY)
  const headingFont = requestedFont(settings.headingFontFamily, DEFAULT_HEADING_FONT_FAMILY)

  setRootProperty('--editor-font-family', buildFontVariable(editorFont, monoFallback))
  setRootProperty('--app-font-family', buildFontVariable(uiFont, sansFallback))
  setRootProperty('--app-heading-font-family', buildFontVariable(headingFont, HEADING_FALLBACK))
}

function applyFontScales(settings: FontSettings): void {
  const normalizedUiFontSize = normalizeUiFontSize(settings.uiFontSize)
  setRootProperty('--app-ui-font-size', `${normalizedUiFontSize}px`)
  setRootProperty('--app-ui-scale', atTextScale(`${getUiFontScale(normalizedUiFontSize)}`))
  setRootProperty(
    '--md-base-font-size',
    atTextScale(`${normalizeMarkdownFontSize(settings.markdownFontSize)}px`),
  )
}

export const FontStyleInjector = () => {
  const fontFamily = useSettingsStore((s) => s.settings.fontFamily)
  const uiFontFamily = useSettingsStore((s) => s.settings.uiFontFamily)
  const uiFontSize = useSettingsStore((s) => s.settings.uiFontSize)
  const markdownFontSize = useSettingsStore((s) => s.settings.markdownFontSize)
  const headingFontFamily = useSettingsStore((s) => s.settings.headingFontFamily)

  useEffect(() => {
    document.documentElement.setAttribute('data-platform', currentPlatform)
    const settings = { fontFamily, uiFontFamily, uiFontSize, markdownFontSize, headingFontFamily }
    applyFontFamilies(settings)
    applyFontScales(settings)
  }, [fontFamily, uiFontFamily, uiFontSize, markdownFontSize, headingFontFamily])

  return null
}
