const BYTE_MAX = 255
const HEX_RADIX = 16
const SHORT_HEX_LENGTH = 4
const PERCENT = 100
const HALF_TURN_DEGREES = 180
const LINEAR_CUTOFF = 0.0031308
const LINEAR_SLOPE = 12.92
const GAMMA_SCALE = 1.055
const GAMMA_OFFSET = 0.055
const GAMMA_EXPONENT = 2.4
const HEX_SHORT = /^#[0-9a-f]{3}$/
const HEX_LONG = /^#[0-9a-f]{6}([0-9a-f]{2})?$/
const RGB_FUNCTION = /^rgba?\(\s*([\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)(?:[\s,/]+([\d.]+%?))?\s*\)$/
const OKLCH_FUNCTION = /^oklch\(\s*([\d.]+%?)\s+([\d.]+)\s+([\d.]+)(?:\s*\/\s*([\d.]+%?))?\s*\)$/

type Triple = readonly [number, number, number]

const LMS_FROM_LAB: readonly Triple[] = [
  [1, 0.3963377774, 0.2158037573],
  [1, -0.1055613458, -0.0638541728],
  [1, -0.0894841775, -1.291485548],
]

const LINEAR_RGB_FROM_LMS: readonly Triple[] = [
  [4.0767416621, -3.3077115913, 0.2309699292],
  [-1.2684380046, 2.6097574011, -0.3413193965],
  [-0.0041960863, -0.7034186147, 1.707614701],
]

const dot = (row: Triple, vector: Triple): number =>
  row[0] * vector[0] + row[1] * vector[1] + row[2] * vector[2]

function clampByte(n: number): number {
  return Math.max(0, Math.min(BYTE_MAX, Math.round(n)))
}

function toHexByte(n: number): string {
  return clampByte(n).toString(HEX_RADIX).padStart(2, '0')
}

function withAlphaByte(hex: string, alpha: number): string {
  return alpha >= 1 ? hex : `${hex}${toHexByte(alpha * BYTE_MAX)}`
}

function expandShortHex(hex: string): string {
  if (hex.length !== SHORT_HEX_LENGTH) return hex
  const [, r, g, b] = hex
  return `#${r}${r}${g}${g}${b}${b}`
}

const CUBE_EXPONENT = 3

function gammaEncode(c: number): number {
  const encoded =
    c <= LINEAR_CUTOFF ? LINEAR_SLOPE * c : GAMMA_SCALE * c ** (1 / GAMMA_EXPONENT) - GAMMA_OFFSET
  return encoded * BYTE_MAX
}

function oklchToHex(l: number, c: number, hDeg: number, alpha: number): string {
  const h = (hDeg * Math.PI) / HALF_TURN_DEGREES
  const lab: Triple = [l, c * Math.cos(h), c * Math.sin(h)]
  const [lc, mc, sc] = LMS_FROM_LAB.map((row) => dot(row, lab) ** CUBE_EXPONENT)
  const lms: Triple = [lc, mc, sc]
  const channels = LINEAR_RGB_FROM_LMS.map((row) => toHexByte(gammaEncode(dot(row, lms))))
  return withAlphaByte(`#${channels.join('')}`, alpha)
}

function parseAlpha(raw: string | undefined): number {
  if (!raw) return 1
  const text = raw.trim()
  if (text.endsWith('%')) return Number.parseFloat(text) / PERCENT
  return Number.parseFloat(text)
}

function rgbToHex(match: RegExpMatchArray): string {
  const [, r, g, b, a] = match
  const hex = `#${toHexByte(Number(r))}${toHexByte(Number(g))}${toHexByte(Number(b))}`
  return withAlphaByte(hex, parseAlpha(a))
}

function oklchMatchToHex(match: RegExpMatchArray): string {
  const [, lRaw, cRaw, hRaw, aRaw] = match
  const l = lRaw.endsWith('%') ? Number.parseFloat(lRaw) / PERCENT : Number.parseFloat(lRaw)
  return oklchToHex(l, Number(cRaw), Number(hRaw), parseAlpha(aRaw))
}

export function cssColorToHex(value: string): string | null {
  const v = value.trim().toLowerCase()
  if (!v) return null
  if (HEX_SHORT.test(v)) return expandShortHex(v)
  if (HEX_LONG.test(v)) return v
  const rgb = v.match(RGB_FUNCTION)
  if (rgb) return rgbToHex(rgb)
  const oklch = v.match(OKLCH_FUNCTION)
  return oklch ? oklchMatchToHex(oklch) : null
}

export function withAlpha(hex: string, alpha: number): string {
  return `${hex.slice(0, 7)}${toHexByte(alpha * BYTE_MAX)}`
}
