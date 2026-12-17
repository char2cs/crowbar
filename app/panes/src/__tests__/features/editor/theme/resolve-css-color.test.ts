import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  cssColorToHex,
  readSyntaxPalette,
  readTerminalPalette,
  resolveCssVar,
  withAlpha,
} from '@/features/editor/theme/resolve-css-color'

const rootStyle = {
  getPropertyValue: (name: string) =>
    name === '--syntax-comment' ? 'var(--muted-foreground)' : '',
} as unknown as CSSStyleDeclaration

const probeStyle = {
  color: 'rgb(105, 105, 105)',
  getPropertyValue: () => '',
} as unknown as CSSStyleDeclaration

function styleForVarChain(el: Element) {
  return el === document.documentElement ? rootStyle : probeStyle
}

describe('withAlpha', () => {
  it.each([
    ['appends an alpha byte to an opaque hex', '#2a2a2a', 0.5, '#2a2a2a80'],
    ['replaces an existing alpha byte rather than stacking it', '#33445566', 0.1, '#3344551a'],
    ['clamps to a fully transparent byte at the low extreme', '#2a2a2a', 0, '#2a2a2a00'],
    ['clamps to a fully opaque byte at the high extreme', '#2a2a2a', 1, '#2a2a2aff'],
  ])('%s', (_label, hex, alpha, expected) => {
    expect(withAlpha(hex, alpha)).toBe(expected)
  })
})

describe('cssColorToHex', () => {
  it.each([
    ['passes through hex', '#aabbcc', '#aabbcc'],
    ['expands short hex', '#abc', '#aabbcc'],
    ['trims and lowercases hex', '  #ABCDEF ', '#abcdef'],
    ['converts rgb', 'rgb(255, 0, 0)', '#ff0000'],
    ['converts rgba', 'rgba(0, 0, 0, 0.5)', '#00000080'],
    ['converts the oklch white endpoint exactly', 'oklch(1 0 0)', '#ffffff'],
    ['converts the oklch black endpoint exactly', 'oklch(0 0 0)', '#000000'],
    ['handles oklch alpha', 'oklch(1 0 0 / 50%)', '#ffffff80'],
    ['passes through 8-digit hex (rrggbbaa)', '#aabbccdd', '#aabbccdd'],
    ['converts space-separated rgb', 'rgb(255 0 0)', '#ff0000'],
    ['returns null for an empty string', '', null],
    ['returns null for unparseable input', 'not-a-color', null],
  ])('%s', (_label, input, expected) => {
    expect(cssColorToHex(input)).toBe(expected)
  })

  it('converts a known chromatic oklch within tolerance of sRGB red', () => {
    const hex = cssColorToHex('oklch(0.6279 0.2577 29.23)')
    expect(hex).not.toBeNull()
    const r = Number.parseInt((hex as string).slice(1, 3), 16)
    const g = Number.parseInt((hex as string).slice(3, 5), 16)
    const b = Number.parseInt((hex as string).slice(5, 7), 16)
    expect(r).toBeGreaterThan(250)
    expect(g).toBeLessThan(20)
    expect(b).toBeLessThan(20)
  })
})

describe('DOM resolver', () => {
  beforeEach(() => {
    vi.spyOn(window, 'getComputedStyle').mockReturnValue({
      getPropertyValue: (name: string) => (name.startsWith('--') ? 'oklch(1 0 0)' : ''),
    } as unknown as CSSStyleDeclaration)
  })
  afterEach(() => vi.restoreAllMocks())

  it('resolveCssVar converts the computed value to hex', () => {
    expect(resolveCssVar('--syntax-keyword')).toBe('#ffffff')
  })

  it('resolveCssVar returns null for an unset var', () => {
    vi.spyOn(window, 'getComputedStyle').mockReturnValue({
      getPropertyValue: () => '',
    } as unknown as CSSStyleDeclaration)
    expect(resolveCssVar('--nope')).toBeNull()
  })

  it('resolveCssVar resolves var() chains via a temporary element', () => {
    vi.spyOn(window, 'getComputedStyle').mockImplementation(styleForVarChain)
    const appendSpy = vi.spyOn(document.body, 'appendChild').mockImplementation((n) => n as never)
    const removeSpy = vi.spyOn(document.body, 'removeChild').mockImplementation((n) => n as never)
    expect(resolveCssVar('--syntax-comment')).toBe('#696969')
    expect(appendSpy).toHaveBeenCalledOnce()
    expect(removeSpy).toHaveBeenCalledOnce()
  })

  it('readSyntaxPalette returns a hex for every syntax key', () => {
    const palette = readSyntaxPalette()
    expect(palette.keyword).toBe('#ffffff')
    expect(Object.values(palette).every((hex) => hex === '#ffffff')).toBe(true)
    expect(Object.keys(palette)).toContain('markdown-quote')
  })

  it('readTerminalPalette returns a hex for every ANSI key', () => {
    const palette = readTerminalPalette()
    expect(palette.red).toBe('#ffffff')
    expect(Object.values(palette).every((hex) => hex === '#ffffff')).toBe(true)
    expect(Object.keys(palette)).toContain('bright-white')
  })
})
