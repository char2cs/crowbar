import { describe, expect, it } from 'vitest'
import { getImgSrc } from '@/review/image/image-source'

describe('getImgSrc', () => {
  it.each([
    ['AAAA', 'data:image/*;base64,AAAA'],
    ['', undefined],
    [undefined, undefined],
  ])('turns %j into %j', (base64, src) => {
    expect(getImgSrc(base64)).toBe(src)
  })
})
