import { beforeEach, describe, expect, it } from 'vitest'
import { useControlKeyStore } from '@/features/terminal/stores/control-key-store'

const store = () => useControlKeyStore.getState()

beforeEach(() => useControlKeyStore.setState({ heldFor: null }))

describe('the held control key', () => {
  it.each([
    ['a tap holds it', () => store().toggle('a'), 'a'],
    ['a second tap lets it go', () => [store().toggle('a'), store().toggle('a')], null],
    ['a key in its terminal lets it go', () => [store().toggle('a'), store().release('a')], null],
    ['a key elsewhere leaves it', () => [store().toggle('a'), store().release('b')], 'a'],
  ])('%s', (_case, act, heldFor) => {
    act()
    expect(store().heldFor).toBe(heldFor)
  })
})
