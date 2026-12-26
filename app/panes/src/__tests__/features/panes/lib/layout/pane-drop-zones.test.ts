import { describe, expect, it } from 'vitest'
import {
  getPaneDropZoneFromRect,
  getPaneSplitDropOptions,
} from '@/features/panes/lib/layout/pane-drop-zones'

const rect = {
  left: 100,
  top: 200,
  width: 400,
  height: 300,
}

describe('getPaneDropZoneFromRect', () => {
  it.each([
    ['left', { x: 120, y: 350 }],
    ['right', { x: 480, y: 350 }],
    ['top', { x: 300, y: 215 }],
    ['bottom', { x: 300, y: 485 }],
    ['center', { x: 300, y: 350 }],
  ] as const)('resolves the %s zone from a pane rect', (zone, point) => {
    expect(getPaneDropZoneFromRect(point, rect)).toBe(zone)
  })

  it('corners resolve to the nearer edge via the diagonal test', () => {
    const square = { left: 0, top: 0, width: 100, height: 100 }
    const zone = getPaneDropZoneFromRect({ x: 5, y: 5 }, square)
    expect(['left', 'top']).toContain(zone)
  })
})

describe('getPaneSplitDropOptions', () => {
  it.each([
    ['left', { direction: 'horizontal', placement: 'before' }],
    ['right', { direction: 'horizontal', placement: 'after' }],
    ['top', { direction: 'vertical', placement: 'before' }],
    ['bottom', { direction: 'vertical', placement: 'after' }],
    ['center', null],
    [null, null],
  ] as const)('maps the %s zone to %j', (zone, expected) => {
    expect(getPaneSplitDropOptions(zone)).toEqual(expected)
  })
})
