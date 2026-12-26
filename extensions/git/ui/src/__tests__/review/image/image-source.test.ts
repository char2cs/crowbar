import { describe, expect, it } from 'vitest'
import { getImgSrc } from '@/review/image/image-source'

describe('getImgSrc', () => {
  it.each([
    ['AAAA', 'logo.png', 'data:image/*;base64,AAAA'],
    ['AAAA', 'art/logo.SVG', 'data:image/svg+xml;base64,AAAA'],
    ['', 'logo.png', undefined],
    [undefined, 'logo.png', undefined],
  ])('turns %j of %s into %j', (base64, path, src) => {
    expect(getImgSrc(base64, path)).toBe(src)
  })
})
