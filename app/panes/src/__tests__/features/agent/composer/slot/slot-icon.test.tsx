import { describe, expect, it } from 'vitest'
import { slotGlyphOf } from '@/features/agent/composer/slot/slot-icon'

describe('slotGlyphOf', () => {
  it.each([
    { name: 'a known name', icon: 'paperclip', native: 'Paperclip' },
    { name: 'an unknown name', icon: 'nope', native: 'PuzzlePiece' },
    { name: 'no name', icon: undefined, native: 'PuzzlePiece' },
  ])('gives the glyph for $name', ({ icon, native }) => {
    expect(slotGlyphOf(icon).native).toBe(native)
  })
})
