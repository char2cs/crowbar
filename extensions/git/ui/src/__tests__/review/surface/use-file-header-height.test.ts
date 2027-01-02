import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useFileHeaderHeight } from '@/review/surface/use-file-header-height'

afterEach(() => {
  document.documentElement.style.removeProperty('--app-ui-scale')
})

describe('useFileHeaderHeight', () => {
  it.each([
    ['', 44],
    ['0.9', 44],
    ['2', 44],
    ['3.12', 63],
  ])('leaves room for a line of text at the scale "%s"', (scale, height) => {
    document.documentElement.style.setProperty('--app-ui-scale', scale)
    expect(renderHook(() => useFileHeaderHeight()).result.current).toBe(height)
  })
})
