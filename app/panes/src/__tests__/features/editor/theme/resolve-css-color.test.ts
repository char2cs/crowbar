import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  readSyntaxPalette,
  readTerminalPalette,
  resolveCssVar,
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
