import { describe, expect, it } from 'vitest'
import { paintPaneSurface } from '@/entries/pane/paint-pane-surface'

describe('paintPaneSurface', () => {
  it.each([
    ['linux', 'core.editor', 'var(--background)'],
    ['linux', 'core.chat', 'var(--pane-chrome-bg)'],
    ['linux', 'core.console', 'var(--code)'],
    ['macos', 'core.editor', 'var(--background)'],
    ['macos', 'core.chat', 'transparent'],
    ['macos', 'core.console', 'var(--code)'],
    ['ios', 'core.editor', 'var(--background)'],
    ['ios', 'core.chat', 'var(--pane-background)'],
    ['ios', 'core.console', 'var(--pane-background)'],
  ] as const)(
    'fills a %s %s page with the surface develop paints under it',
    (os, typeId, colour) => {
      paintPaneSurface(document.body, typeId, os)
      expect(document.body.style.backgroundColor).toBe(colour)
    },
  )
})
