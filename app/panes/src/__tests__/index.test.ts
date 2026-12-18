import { afterEach, describe, expect, it } from 'vitest'
import { INDEX_CSS } from '@/__tests__/__fixtures__/index-css'

function reducedMotionRule() {
  const style = document.createElement('style')
  style.textContent = INDEX_CSS
  document.head.appendChild(style)
  const media = Array.from(style.sheet?.cssRules ?? []).find(
    (rule): rule is CSSMediaRule =>
      rule instanceof CSSMediaRule && rule.conditionText.includes('prefers-reduced-motion'),
  )
  return media?.cssRules[0] as CSSStyleRule | undefined
}

afterEach(() => {
  document.head.querySelectorAll('style').forEach((style) => style.remove())
})

describe('prefers-reduced-motion kill-switch', () => {
  it('cuts animation and transition durations to near zero', () => {
    const rule = reducedMotionRule()

    expect(rule?.style.getPropertyValue('animation-duration')).toBe('0.01ms')
    expect(rule?.style.getPropertyValue('transition-duration')).toBe('0.01ms')
  })

  it.each(['.animate-spin', '[data-essential-motion]', '[data-essential-motion] *'])(
    'exempts %s from the kill-switch',
    (exempt) => {
      expect(reducedMotionRule()?.selectorText).toContain(exempt)
    },
  )
})
