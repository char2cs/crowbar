import { BUNDLED_FONTS } from '@/features/settings/config/bundled-fonts'
import type { FontInfo } from '@/features/settings/stores/types/font-info'

interface FontOption {
  value: string
  label: string
}

interface FontSource {
  systemFonts: FontInfo[]
  monospaceOnly: boolean
}

interface CustomFontOption {
  isValid: boolean
  value: string
  resolvedValue: string
  primaryValue: string | undefined
}

interface FontList {
  fonts: FontInfo[]
  bundledCount: number
}

export function listFonts({ systemFonts, monospaceOnly }: FontSource): FontList {
  const bundledFonts = monospaceOnly ? BUNDLED_FONTS.filter((f) => f.is_monospace) : BUNDLED_FONTS
  const systemFontFamilies = new Set(systemFonts.map((f) => f.family))
  const uniqueBundledFonts = bundledFonts.filter((f) => !systemFontFamilies.has(f.family))
  return {
    fonts: [...uniqueBundledFonts, ...systemFonts],
    bundledCount: uniqueBundledFonts.length,
  }
}

export function buildFontOptions({ fonts, bundledCount }: FontList): FontOption[] {
  return fonts.map((font, index) => ({
    value: font.family,
    label: index < bundledCount ? `${font.family} (bundled)` : font.family,
  }))
}

export function withCustomFontOption(
  options: FontOption[],
  custom: CustomFontOption,
): FontOption[] {
  const currentFontInList = options.some((option) => option.value === custom.resolvedValue)
  const isShown = !currentFontInList && custom.isValid && custom.primaryValue && custom.value.trim()
  if (!isShown) return options
  return [{ value: custom.resolvedValue, label: `${custom.resolvedValue} (custom)` }, ...options]
}
