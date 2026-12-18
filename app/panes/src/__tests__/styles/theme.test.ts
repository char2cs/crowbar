import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { cssColorToHex } from '@/features/editor/theme/resolve-css-color'
import { SYNTAX_TOKEN_KEYS } from '@/features/editor/theme/syntax-token-key'

const themeCss = await readFile(join(import.meta.dirname, '../../styles/theme.css'), 'utf8')

const AA = 4.5
const LIGHT_BACKGROUND = '#ffffff'
const DARK_BLOCK_START = themeCss.search(/^\.dark\s*\{/m)
const darkBlock = themeCss.slice(DARK_BLOCK_START)
const rootBlock = themeCss.slice(0, DARK_BLOCK_START)

const BOUND = new Set([
  'comment',
  'variable',
  'punctuation',
  'operator',
  'error',
  'markdown-strikethrough',
  'markdown-quote',
])
const dedicated = SYNTAX_TOKEN_KEYS.filter((key) => !BOUND.has(key))

function lastValue(block: string, name: string): string | null {
  const matches = [...block.matchAll(new RegExp(`${name}:\\s*([^;]+);`, 'g'))]
  return matches.at(-1)?.[1].trim() ?? null
}

function darkValue(name: string): string | null {
  const raw = lastValue(darkBlock, name)
  const alias = raw?.match(/^var\((--syntax-[\w-]+)\)$/)?.[1]
  return alias ? darkValue(alias) : raw
}

function lightValue(name: string): string | null {
  return lastValue(rootBlock, name)
}

function hexOf(raw: string | null): string {
  return cssColorToHex(raw ?? '') ?? ''
}

function luminance(hex: string): number {
  const digits = hex.replace('#', '').slice(0, 6)
  const [r, g, b] = [0, 2, 4].map((i) => {
    const channel = Number.parseInt(digits.slice(i, i + 2), 16) / 255
    return channel <= 0.03928 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrast(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (light + 0.05) / (dark + 0.05)
}

describe('theme.css syntax tokens', () => {
  it.each(SYNTAX_TOKEN_KEYS)('declares --syntax-%s', (key) => {
    expect(themeCss.includes(`--syntax-${key}:`)).toBe(true)
  })

  it.each(dedicated)('dark --syntax-%s clears WCAG AA against --background', (key) => {
    const ratio = contrast(hexOf(darkValue(`--syntax-${key}`)), hexOf(darkValue('--background')))
    expect(ratio).toBeGreaterThanOrEqual(AA)
  })

  it.each(dedicated)('light --syntax-%s clears WCAG AA against the light background', (key) => {
    const ratio = contrast(hexOf(lightValue(`--syntax-${key}`)), LIGHT_BACKGROUND)
    expect(ratio).toBeGreaterThanOrEqual(AA)
  })
})

describe('theme.css destructive fill', () => {
  it.each([
    ['light', LIGHT_BACKGROUND, () => hexOf(lightValue('--destructive'))],
    ['dark', hexOf(darkValue('--destructive-foreground')), () => hexOf(darkValue('--destructive'))],
  ])('carries its %s button text at WCAG AA', (_theme, text, fill) => {
    expect(contrast(text, fill())).toBeGreaterThanOrEqual(AA)
  })
})

describe('theme.css brand', () => {
  it.each([
    ['light', rootBlock],
    ['dark', darkBlock],
  ])('gives --brand a value in the %s theme', (_theme, block) => {
    expect(block).toMatch(/^\s*--brand:\s*[^;\s][^;]*;/m)
  })
})
