import { describe, expect, it } from 'vitest'
import { isImagePath } from '@/review/image/image-path'

describe('isImagePath', () => {
  it.each([
    ['logo.png', true],
    ['src/photo.JPG', true],
    ['icon.svg?raw', true],
    ['shot.webp#frag', true],
    ['scan.BMP', true],
    ['favicon.ico', false],
    ['scan.tiff', false],
    ['readme.md', false],
    ['archive.tar.gz', false],
    ['', false],
  ])('%j is an image: %s', (path, expected) => {
    expect(isImagePath(path)).toBe(expected)
  })
})
