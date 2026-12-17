import { describe, it, expect } from 'vitest'
import {
  activeSlotStyling,
  inactiveSlotStyling,
} from '@/features/workspace/lib/workspace-slot-style'

describe('workspace slot styling', () => {
  it.each([
    ['active', activeSlotStyling, 'contents', false],
    [
      'inactive (dropped from the render tree, widgets go dormant)',
      inactiveSlotStyling,
      'none',
      true,
    ],
  ])('%s: display %s, inert %s', (_name, styling, display, inert) => {
    const result = styling()
    expect(result.style).toEqual({ display })
    expect(result.inert).toBe(inert)
  })
})
