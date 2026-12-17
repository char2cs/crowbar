import { useEffect, useState } from 'react'
import {
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import {
  getPrimaryFontFamily,
  resolveAvailableFontFamily,
} from '@/features/settings/lib/font-family-resolution'
import { useFontStore } from '@/features/settings/stores/font-store'
import type { FontInfo } from '@/features/settings/stores/types/font'
import { Select, SelectContent } from '@/components/ui/select'
import { SelectTrigger } from '@/components/ui/select-trigger'
import { SelectValue } from '@/components/ui/select-value'
import { SelectItem } from '@/components/ui/select-item'

const BUNDLED_FONTS: FontInfo[] = [
  {
    name: 'CalSansUI',
    family: 'CalSansUI',
    style: 'Regular',
    is_monospace: false,
  },
  {
    name: 'Geist Variable',
    family: 'Geist Variable',
    style: 'Regular',
    is_monospace: false,
  },
  {
    name: 'Instrument Serif',
    family: 'Instrument Serif',
    style: 'Regular',
    is_monospace: false,
  },
  {
    name: 'Geist Mono Variable',
    family: 'Geist Mono Variable',
    style: 'Regular',
    is_monospace: true,
  },
]

interface FontSelectorProps {
  value: string
  onChange: (fontFamily: string) => void
  className?: string
  monospaceOnly?: boolean
}

export const FontSelector = ({
  value,
  onChange,
  className = '',
  monospaceOnly = false,
}: FontSelectorProps) => {
  const availableFonts = useFontStore.use.availableFonts()
  const monospaceFonts = useFontStore.use.monospaceFonts()
  const { loadAvailableFonts, loadMonospaceFonts, validateFont } = useFontStore.use.actions()

  const [isCustomFontValid, setIsCustomFontValid] = useState(false)

  useEffect(() => {
    if (monospaceOnly) {
      loadMonospaceFonts(true)
    } else {
      loadAvailableFonts(true)
    }
  }, [monospaceOnly, loadAvailableFonts, loadMonospaceFonts])

  const systemFonts = monospaceOnly ? monospaceFonts : availableFonts
  const bundledFonts = monospaceOnly ? BUNDLED_FONTS.filter((f) => f.is_monospace) : BUNDLED_FONTS

  const systemFontFamilies = new Set(systemFonts.map((f) => f.family))
  const uniqueBundledFonts = bundledFonts.filter((f) => !systemFontFamilies.has(f.family))
  const fonts = [...uniqueBundledFonts, ...systemFonts]
  const availableFontFamilies = fonts.map((font) => font.family)
  const fallbackFontFamily = monospaceOnly ? DEFAULT_MONO_FONT_FAMILY : DEFAULT_UI_FONT_FAMILY
  const resolvedValue = resolveAvailableFontFamily(value, fallbackFontFamily, availableFontFamilies)
  const primaryValue = getPrimaryFontFamily(value)

  const fontOptions = fonts.map((font: FontInfo, index) => ({
    value: font.family,
    label: index < uniqueBundledFonts.length ? `${font.family} (bundled)` : font.family,
  }))

  const currentFontInList = fontOptions.some((option) => option.value === resolvedValue)
  if (!currentFontInList && isCustomFontValid && primaryValue && value && value.trim() !== '') {
    fontOptions.unshift({
      value: resolvedValue,
      label: `${resolvedValue} (custom)`,
    })
  }

  useEffect(() => {
    if (value !== resolvedValue) {
      onChange(resolvedValue)
    }
  }, [onChange, resolvedValue, value])

  useEffect(() => {
    if (!primaryValue || value !== resolvedValue) {
      setIsCustomFontValid(false)
      return
    }

    if (availableFontFamilies.some((family) => family === resolvedValue)) {
      setIsCustomFontValid(false)
      return
    }

    let cancelled = false

    void (async () => {
      const isValid = await validateFont(primaryValue)
      if (!cancelled) {
        setIsCustomFontValid(isValid)
      }
    })()

    return () => {
      cancelled = true
    }
  }, [availableFontFamilies, primaryValue, resolvedValue, validateFont, value])

  const handleFontChange = (fontFamily: string) => {
    onChange(fontFamily)
  }

  return (
    <Select
      items={fontOptions}
      value={resolvedValue}
      onValueChange={(val) => {
        if (val) handleFontChange(val)
      }}
    >
      <SelectTrigger size="sm" className={className}>
        <SelectValue placeholder="Select font" />
      </SelectTrigger>
      <SelectContent>
        {fontOptions.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>
            {opt.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
