import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
import { useFileHeaderRoom } from '@/review/surface/use-file-header-room'

afterEach(() => {
  document.documentElement.style.removeProperty('--app-ui-scale')
  vi.restoreAllMocks()
})

describe('useFileHeaderRoom', () => {
  it.each([
    ['', false, { height: 44, rows: 1 }],
    ['0.9', false, { height: 44, rows: 1 }],
    ['2', false, { height: 44, rows: 1 }],
    ['3.12', false, { height: 63, rows: 1 }],
    ['1.35', true, { height: 44, rows: 1 }],
    ['1.65', true, { height: 66, rows: 2 }],
    ['3.12', true, { height: 125, rows: 2 }],
  ])('at the scale "%s", under a finger: %s, is %o', (scale, touched, room) => {
    pointer(touched)
    document.documentElement.style.setProperty('--app-ui-scale', scale)
    expect(renderHook(() => useFileHeaderRoom()).result.current).toEqual(room)
  })
})
