import { COMMON_TERMINAL_NERD_FONTS } from '@/features/terminal/lib/xterm/terminal-fonts'
import type { FontInfo } from '@/features/settings/stores/types/font-info'

interface TerminalFontOption {
  value: string
  label: string
}

export function buildTerminalFontOptions(
  monospaceFonts: FontInfo[],
  currentFamily: string,
): TerminalFontOption[] {
  const installedNerdFonts = COMMON_TERMINAL_NERD_FONTS.filter((nerdFont) =>
    monospaceFonts.some((sysFont) => sysFont.family === nerdFont),
  )
  const nerdOptions = installedNerdFonts.map((font) => ({
    value: font,
    label: `${font} (Nerd Font)`,
  }))
  const otherOptions = monospaceFonts.flatMap((font) =>
    COMMON_TERMINAL_NERD_FONTS.includes(font.family)
      ? []
      : [{ value: font.family, label: font.family }],
  )
  const options = [...nerdOptions, ...otherOptions]

  if (!currentFamily || options.some((opt) => opt.value === currentFamily)) return options
  return [{ value: currentFamily, label: `${currentFamily} (Custom)` }, ...options]
}
