import { describe, expect, it } from 'vitest'
import { cssColorToHex, withAlpha } from '@/lib/styling/css-color'

describe('withAlpha', () => {
  it.each([
    ['#2a2a2a', 0.5, '#2a2a2a80'],
    ['#33445566', 0.1, '#3344551a'],
    ['#2a2a2a', 0, '#2a2a2a00'],
    ['#2a2a2a', 1, '#2a2a2aff'],
  ])('%s at %s becomes %s', (hex, alpha, expected) => {
    expect(withAlpha(hex, alpha)).toBe(expected)
  })
})

describe('cssColorToHex', () => {
  it.each([
    ['#aabbcc', '#aabbcc'],
    ['#abc', '#aabbcc'],
    ['  #ABCDEF ', '#abcdef'],
    ['#aabbccdd', '#aabbccdd'],
    ['rgb(255, 0, 0)', '#ff0000'],
    ['rgba(0, 0, 0, 0.5)', '#00000080'],
    ['rgb(255 0 0)', '#ff0000'],
    ['oklch(1 0 0)', '#ffffff'],
    ['oklch(0 0 0)', '#000000'],
    ['oklch(1 0 0 / 50%)', '#ffffff80'],
    ['', null],
    ['not-a-color', null],
  ])('%j becomes %j', (input, expected) => {
    expect(cssColorToHex(input)).toBe(expected)
  })

  it.each([
    ['red', 1, 250, 255],
    ['green', 3, 0, 19],
    ['blue', 5, 0, 19],
  ])('converts a chromatic oklch near sRGB red: %s channel', (_channel, at, min, max) => {
    const hex = cssColorToHex('oklch(0.6279 0.2577 29.23)') as string
    const value = Number.parseInt(hex.slice(at, at + 2), 16)
    expect(value).toBeGreaterThanOrEqual(min)
    expect(value).toBeLessThanOrEqual(max)
  })
})
