import { afterEach, describe, expect, it } from 'vitest'
import { followSurroundings } from '@/entries/surface/follow-surroundings'
import { hasDeviceTrait } from '@/lib/shell/device-traits'
import type { DeviceTrait } from '@/sdk/around/device-trait'
import type { Surroundings } from '@/sdk/around/surroundings'

const root = document.documentElement
const SAFE_AREA = { top: 1, left: 2, bottom: 34, right: 3 }
const TRAITS: { trait: DeviceTrait; attribute: string }[] = [
  { trait: 'increasedContrast', attribute: 'data-increased-contrast' },
  { trait: 'boldText', attribute: 'data-bold-text' },
  { trait: 'reducedMotion', attribute: 'data-reduced-motion' },
]

function shell() {
  let tell: (around: Surroundings) => void = () => undefined
  followSurroundings({ onSurroundings: (listener) => ((tell = listener), () => undefined) })
  return (traits: DeviceTrait[]) => tell({ safeArea: SAFE_AREA, traits })
}

afterEach(() => shell()([]))

describe('followSurroundings', () => {
  it.each(TRAITS)('marks the page with $trait for as long as it holds', ({ trait, attribute }) => {
    const tell = shell()
    tell([trait])
    expect(root.hasAttribute(attribute)).toBe(true)
    tell([])
    expect(root.hasAttribute(attribute)).toBe(false)
  })

  it('gives the page its safe area and says whether a keyboard is plugged in', () => {
    shell()(['hardwareKeyboard'])
    const sides = ['top', 'left', 'bottom', 'right'].map((side) =>
      root.style.getPropertyValue(`--safe-${side}`),
    )
    expect(sides).toEqual(['1px', '2px', '34px', '3px'])
    expect(hasDeviceTrait('hardwareKeyboard')).toBe(true)
  })
})
