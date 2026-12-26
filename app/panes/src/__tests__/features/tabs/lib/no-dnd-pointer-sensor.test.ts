import { describe, expect, it } from 'vitest'
import { NoDndPointerSensor } from '@/features/tabs/lib/no-dnd-pointer-sensor'

function pointerDown(init: { isPrimary: boolean; button: number }, insideNoDnd = false) {
  const target = document.createElement('div')
  const inner = document.createElement('span')
  if (insideNoDnd) target.setAttribute('data-no-dnd', '')
  target.appendChild(inner)
  const nativeEvent = { ...init, target: inner } as unknown as PointerEvent
  return NoDndPointerSensor.activators[0].handler({ nativeEvent })
}

describe('NoDndPointerSensor', () => {
  it.each([
    ['a primary left press', { isPrimary: true, button: 0 }, false, true],
    ['a secondary pointer', { isPrimary: false, button: 0 }, false, false],
    ['a right press', { isPrimary: true, button: 2 }, false, false],
    ['a press inside a no-dnd region', { isPrimary: true, button: 0 }, true, false],
  ])('%s starts a drag: %s', (_name, init, insideNoDnd, starts) => {
    expect(pointerDown(init, insideNoDnd)).toBe(starts)
  })
})
