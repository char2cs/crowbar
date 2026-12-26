import { afterEach, describe, expect, it } from 'vitest'
import {
  beginSelectionDrag,
  endSelectionDrag,
  isSelectionDragging,
} from '@/features/editor/lib/selection/selection-drag'

const attr = () => document.documentElement.getAttribute('data-editor-selecting')

describe('selection-drag', () => {
  afterEach(() => {
    while (isSelectionDragging()) endSelectionDrag()
  })

  it.each([
    ['a single drag', 1],
    ['overlapping drags from separate panes', 2],
  ])(
    'publishes %s as both a flag and the CSS attribute until the last one ends',
    (_label, drags) => {
      expect(isSelectionDragging()).toBe(false)
      expect(attr()).toBeNull()

      for (let i = 0; i < drags; i++) beginSelectionDrag()
      for (let i = 1; i < drags; i++) endSelectionDrag()
      expect(isSelectionDragging()).toBe(true)
      expect(attr()).toBe('1')

      endSelectionDrag()
      expect(isSelectionDragging()).toBe(false)
      expect(attr()).toBeNull()
    },
  )

  it('ignores an end with no drag in flight', () => {
    endSelectionDrag()
    endSelectionDrag()
    expect(isSelectionDragging()).toBe(false)
    expect(attr()).toBeNull()

    beginSelectionDrag()
    expect(attr()).toBe('1')
    endSelectionDrag()
    expect(attr()).toBeNull()
  })
})
