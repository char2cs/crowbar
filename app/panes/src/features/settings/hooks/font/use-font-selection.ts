import { useEffect } from 'react'
import {
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import { useCustomFontValidity } from '@/features/settings/hooks/font/use-custom-font-validity'
import {
  getPrimaryFontFamily,
  resolveAvailableFontFamily,
} from '@/features/settings/lib/font/font-family-resolution'
import {
  buildFontOptions,
  listFonts,
  withCustomFontOption,
} from '@/features/settings/lib/font/font-options'
import { useFontStore } from '@/features/settings/stores/font-store'

interface FontScope {
  monospaceOnly: boolean
}

function useLoadedFonts({ monospaceOnly }: FontScope) {
  const availableFonts = useFontStore.use.availableFonts()
  const monospaceFonts = useFontStore.use.monospaceFonts()
  const { refreshAvailableFonts, refreshMonospaceFonts } = useFontStore.use.actions()

  useEffect(() => {
    void (monospaceOnly ? refreshMonospaceFonts() : refreshAvailableFonts())
  }, [monospaceOnly, refreshAvailableFonts, refreshMonospaceFonts])

  return monospaceOnly ? monospaceFonts : availableFonts
}

export function useFontSelection(value: string, { monospaceOnly }: FontScope) {
  const systemFonts = useLoadedFonts({ monospaceOnly })
  const validateFont = useFontStore.use.actions().validateFont

  const fontList = listFonts({ systemFonts, monospaceOnly })
  const availableFontFamilies = fontList.fonts.map((font) => font.family)
  const fallbackFontFamily = monospaceOnly ? DEFAULT_MONO_FONT_FAMILY : DEFAULT_UI_FONT_FAMILY
  const resolvedValue = resolveAvailableFontFamily(value, fallbackFontFamily, availableFontFamilies)
  const primaryValue = getPrimaryFontFamily(value)
  const isValid = useCustomFontValidity(
    { value, resolvedValue, primaryValue, availableFontFamilies },
    validateFont,
  )
  const fontOptions = withCustomFontOption(buildFontOptions(fontList), {
    isValid,
    value,
    resolvedValue,
    primaryValue,
  })

  return { resolvedValue, fontOptions }
}
