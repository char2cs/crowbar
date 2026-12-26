import { afterEach, describe, expect, it, vi } from 'vitest'
import { hasDocument, hasWindow } from '@/features/settings/lib/shell/browser-environment'

afterEach(() => vi.unstubAllGlobals())

describe('browser environment', () => {
  it.each([
    ['window', hasWindow],
    ['document', hasDocument],
  ])('reports %s as present in the DOM test environment', (_name, check) => {
    expect(check()).toBe(true)
  })

  it.each([
    ['window', hasWindow],
    ['document', hasDocument],
  ])('reports %s as absent once it is removed', (name, check) => {
    vi.stubGlobal(name, undefined)

    expect(check()).toBe(false)
  })
})
