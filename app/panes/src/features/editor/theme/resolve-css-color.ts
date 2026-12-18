import type { SyntaxTokenKey } from '@/features/editor/theme/syntax-token-key'
import { SYNTAX_TOKEN_KEYS } from '@/features/editor/theme/syntax-token-key'
import type { TerminalAnsiKey } from '@/features/editor/theme/terminal-ansi-key'
import { TERMINAL_ANSI_KEYS } from '@/features/editor/theme/terminal-ansi-key'

const BYTE_MAX = 255
const HEX_RADIX = 16
const SHORT_HEX_LENGTH = 4
const HALF_TURN_DEGREES = 180
const CUBE = 3
const SHORT_HEX = /^#[0-9a-f]{3}$/
const LONG_HEX = /^#[0-9a-f]{6}([0-9a-f]{2})?$/
const RGB_FUNCTION = /^rgba?\(\s*([\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)(?:[\s,/]+([\d.]+%?))?\s*\)$/
const OKLCH_FUNCTION = /^oklch\(\s*([\d.]+%?)\s+([\d.]+)\s+([\d.]+)(?:\s*\/\s*([\d.]+%?))?\s*\)$/

const SRGB = {
  linearThreshold: 0.0031308,
  linearScale: 12.92,
  gammaScale: 1.055,
  gammaExponent: 2.4,
  gammaOffset: 0.055,
}

const LMS_FROM_AB = {
  lA: 0.3963377774,
  lB: 0.2158037573,
  mA: 0.1055613458,
  mB: 0.0638541728,
  sA: 0.0894841775,
  sB: 1.291485548,
}

const LINEAR_RGB_FROM_LMS = {
  r: [4.0767416621, -3.3077115913, 0.2309699292],
  g: [-1.2684380046, 2.6097574011, -0.3413193965],
  b: [-0.0041960863, -0.7034186147, 1.707614701],
}

function clamp255(n: number): number {
  return Math.max(0, Math.min(BYTE_MAX, Math.round(n)))
}

function toHexByte(n: number): string {
  return clamp255(n).toString(HEX_RADIX).padStart(2, '0')
}

function expandShortHex(hex: string): string {
  if (hex.length === SHORT_HEX_LENGTH) {
    const [, r, g, b] = hex
    return `#${r}${r}${g}${g}${b}${b}`
  }
  return hex
}

function gammaEncode(c: number): number {
  const linear = c <= SRGB.linearThreshold
  const v = linear
    ? SRGB.linearScale * c
    : SRGB.gammaScale * c ** (1 / SRGB.gammaExponent) - SRGB.gammaOffset
  return v * BYTE_MAX
}

function mix(weights: number[], lc: number, mc: number, sc: number): number {
  const [wl = 0, wm = 0, ws = 0] = weights
  return wl * lc + wm * mc + ws * sc
}

function withOptionalAlpha(hex: string, alpha: number): string {
  return alpha >= 1 ? hex : `${hex}${toHexByte(alpha * BYTE_MAX)}`
}

function oklchToHex(l: number, c: number, hDeg: number, alpha: number): string {
  const h = (hDeg * Math.PI) / HALF_TURN_DEGREES
  const a = c * Math.cos(h)
  const b = c * Math.sin(h)

  const lc = (l + LMS_FROM_AB.lA * a + LMS_FROM_AB.lB * b) ** CUBE
  const mc = (l - LMS_FROM_AB.mA * a - LMS_FROM_AB.mB * b) ** CUBE
  const sc = (l - LMS_FROM_AB.sA * a - LMS_FROM_AB.sB * b) ** CUBE

  const channels = [LINEAR_RGB_FROM_LMS.r, LINEAR_RGB_FROM_LMS.g, LINEAR_RGB_FROM_LMS.b]
  const bytes = channels.map((weights) => toHexByte(gammaEncode(mix(weights, lc, mc, sc))))
  return withOptionalAlpha(`#${bytes.join('')}`, alpha)
}

function parseAlpha(raw: string | undefined): number {
  if (!raw) return 1
  const t = raw.trim()
  if (t.endsWith('%')) return Number.parseFloat(t) / 100
  return Number.parseFloat(t)
}

function rgbToHex(match: RegExpMatchArray): string {
  const [, r, g, b, a] = match
  const hex = `#${toHexByte(Number(r))}${toHexByte(Number(g))}${toHexByte(Number(b))}`
  return withOptionalAlpha(hex, parseAlpha(a))
}

function oklchMatchToHex(match: RegExpMatchArray): string {
  const [, lRaw = '', cRaw, hRaw, aRaw] = match
  const l = lRaw.endsWith('%') ? Number.parseFloat(lRaw) / 100 : Number.parseFloat(lRaw)
  return oklchToHex(l, Number(cRaw), Number(hRaw), parseAlpha(aRaw))
}

export function cssColorToHex(value: string): string | null {
  const v = value.trim().toLowerCase()
  if (!v) return null

  if (SHORT_HEX.test(v)) return expandShortHex(v)
  if (LONG_HEX.test(v)) return v

  const rgb = v.match(RGB_FUNCTION)
  if (rgb) return rgbToHex(rgb)

  const oklch = v.match(OKLCH_FUNCTION)
  if (oklch) return oklchMatchToHex(oklch)

  return null
}

export function withAlpha(hex: string, alpha: number): string {
  return `${hex.slice(0, 7)}${toHexByte(alpha * BYTE_MAX)}`
}

export function resolveCssVar(name: string, el: Element = document.documentElement): string | null {
  const raw = getComputedStyle(el).getPropertyValue(name).trim()
  if (!raw) return null

  return cssColorToHex(raw.startsWith('var(') ? computedColorOf(raw) : raw)
}

function computedColorOf(cssValue: string): string {
  const tmp = document.createElement('span')
  tmp.style.color = cssValue
  document.body.appendChild(tmp)
  const resolved = getComputedStyle(tmp).color
  document.body.removeChild(tmp)
  return resolved
}

function readPalette<K extends string>(
  keys: readonly K[],
  prefix: string,
): Partial<Record<K, string>> {
  const resolved = keys.flatMap((key) => {
    const hex = resolveCssVar(`${prefix}${key}`)
    return hex ? [[key, hex] as const] : []
  })
  return Object.fromEntries(resolved) as Partial<Record<K, string>>
}

export function readSyntaxPalette(): Partial<Record<SyntaxTokenKey, string>> {
  return readPalette(SYNTAX_TOKEN_KEYS, '--syntax-')
}

export function readTerminalPalette(): Partial<Record<TerminalAnsiKey, string>> {
  return readPalette(TERMINAL_ANSI_KEYS, '--terminal-')
}
