import { describe, expect, it } from 'vitest'
import { required } from '@/features/editor/markdown/plate/rule/markdown-required'

describe('required', () => {
  it.each([[0], [''], [false], ['x']])('returns %j', (value) => {
    expect(required(value, 'thing')).toBe(value)
  })

  it.each([[null], [undefined]])('throws naming the dependency for %s', (value) => {
    expect(() => required(value, 'thing')).toThrow('missing markdown dependency: thing')
  })
})
