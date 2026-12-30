import { describe, expect, it } from 'vitest'
import { followVisibleHeight } from '@/entries/surface/follow-visible-height'

const root = document.documentElement

describe('followVisibleHeight', () => {
  it.each([
    { height: 516, duration: 0.25, keyboard: true },
    { height: 852, duration: 0, keyboard: false },
  ])('makes the page $height high, with the keyboard up: $keyboard', (told) => {
    followVisibleHeight({ onVisibleHeight: (listener) => (listener(told), () => undefined) })
    expect(root.style.getPropertyValue('--visible-height')).toBe(`${told.height}px`)
    expect(root.style.getPropertyValue('--visible-duration')).toBe(`${told.duration}s`)
    expect(root.hasAttribute('data-keyboard')).toBe(told.keyboard)
  })
})
