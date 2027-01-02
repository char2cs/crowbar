import { afterEach, describe, expect, it, vi } from 'vitest'
import { localKeys, readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('local storage', () => {
  it('reads absent and writes false when storage throws', () => {
    const blocked = () => {
      throw new DOMException('blocked', 'SecurityError')
    }
    vi.stubGlobal('localStorage', { getItem: blocked, setItem: blocked, removeItem: blocked })

    expect(localKeys('k')).toEqual([])
    expect(readLocal('k')).toBeNull()
    expect(writeLocal('k', 'v')).toBe(false)
    expect(() => removeLocal('k')).not.toThrow()
  })

  it('round-trips a value when storage works', () => {
    expect(writeLocal('k', 'v')).toBe(true)
    expect(readLocal('k')).toBe('v')
    writeLocal('other', 'v')
    expect(localKeys('k')).toEqual(['k'])
    removeLocal('k')
    expect(readLocal('k')).toBeNull()
  })
})
