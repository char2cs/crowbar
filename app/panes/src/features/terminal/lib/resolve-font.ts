import { TERMINAL_NERD_FONT_FALLBACKS } from './terminal-fonts'

const WINDOWS_FALLBACK = 'Consolas'
const MAC_FALLBACK = 'Menlo'
const LINUX_FALLBACK = '"Liberation Mono"'
const CSS_GENERIC_FONT_FAMILIES = [
  'cursive',
  'emoji',
  'fangsong',
  'fantasy',
  'math',
  'monospace',
  'sans-serif',
  'serif',
  'system-ui',
  'ui-monospace',
  'ui-rounded',
  'ui-sans-serif',
  'ui-serif',
]

interface FamilyScan {
  families: string[]
  current: string
  quote: string | null
}

function isGenericFamily(name: string): boolean {
  return CSS_GENERIC_FONT_FAMILIES.includes(name.toLowerCase())
}

function getPlatformFallback(): string {
  const ua = typeof navigator === 'undefined' ? '' : navigator.userAgent
  if (/Windows/i.test(ua)) return WINDOWS_FALLBACK
  if (/Mac/i.test(ua)) return MAC_FALLBACK
  return LINUX_FALLBACK
}

function stripWrappingQuotes(name: string): string {
  return name.trim().replace(/^['"]+|['"]+$/g, '')
}

function quoteFontName(name: string): string {
  const normalized = stripWrappingQuotes(name)
  if (!normalized) return ''
  if (isGenericFamily(normalized)) return normalized
  return `"${normalized.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`
}

function finishedFamily(current: string): string[] {
  const family = stripWrappingQuotes(current)
  return family ? [family] : []
}

function scanChar(scan: FamilyScan, char: string): FamilyScan {
  const opensQuote = (char === '"' || char === "'") && !scan.quote
  if (opensQuote) return { ...scan, quote: char, current: scan.current + char }
  if (char === scan.quote) return { ...scan, quote: null, current: scan.current + char }
  const endsFamily = char === ',' && !scan.quote
  if (!endsFamily) return { ...scan, current: scan.current + char }
  return { ...scan, families: [...scan.families, ...finishedFamily(scan.current)], current: '' }
}

function splitFontFamilyList(fontFamily: string): string[] {
  const start: FamilyScan = { families: [], current: '', quote: null }
  const end = [...fontFamily].reduce(scanChar, start)
  return [...end.families, ...finishedFamily(end.current)]
}

function uniqueFontFamilies(families: string[]): string[] {
  const normalized = families.flatMap((family) => {
    const name = stripWrappingQuotes(family)
    return name ? [name] : []
  })
  const lower = normalized.map((name) => name.toLowerCase())
  return normalized.filter((_, index) => lower.indexOf(lower[index]) === index)
}

function buildTerminalFontFamily(primaryFont: string): string {
  const requestedFonts = splitFontFamilyList(primaryFont)
  const concreteRequestedFonts = requestedFonts.filter(
    (font) => !isGenericFamily(stripWrappingQuotes(font)),
  )
  const platformFallback = getPlatformFallback()
  return uniqueFontFamilies([
    ...concreteRequestedFonts,
    ...TERMINAL_NERD_FONT_FALLBACKS,
    platformFallback,
    'monospace',
  ])
    .flatMap((font) => quoteFontName(font) || [])
    .join(', ')
}

async function loadAndVerifyFont(fontFamily: string, fontSize: number): Promise<boolean> {
  const testString = `${fontSize}px "${fontFamily}"`

  try {
    await document.fonts.load(testString)
  } catch {
    return false
  }

  return document.fonts.check(testString)
}

const SYMBOL_FALLBACK_FONT = 'Symbols Nerd Font Mono'

async function ensureSymbolFallbackFontLoaded(fontSize: number): Promise<void> {
  if (typeof document === 'undefined' || !document.fonts) return
  try {
    await document.fonts.load(`${fontSize}px "${SYMBOL_FALLBACK_FONT}"`)
  } catch {
    return
  }
}

export async function resolveTerminalFont(
  requestedFont: string,
  fontSize: number,
): Promise<string> {
  await ensureSymbolFallbackFontLoaded(fontSize)
  const preferred = (await loadAndVerifyFont(requestedFont, fontSize))
    ? requestedFont
    : getPlatformFallback()
  return buildTerminalFontFamily(preferred)
}
