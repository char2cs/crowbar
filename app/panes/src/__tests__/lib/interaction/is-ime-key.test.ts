import { describe, expect, it } from 'vitest'
import { isImeKey } from '@/lib/interaction/is-ime-key'

describe('isImeKey', () => {
  it.each([
    ['a key typed while composing', { isComposing: true, keyCode: 13 }, true],
    ['the key that ends a composition in WebKit', { isComposing: false, keyCode: 229 }, true],
    ['an ordinary key', { isComposing: false, keyCode: 13 }, false],
  ])('knows %s', (_, event, expected) => {
    expect(isImeKey(event)).toBe(expected)
  })
})
