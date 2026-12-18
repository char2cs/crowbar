import { describe, expect, it } from 'vitest'
import {
  isImagePath,
  isSelfLoading,
  mimeForPath,
  resolveAssetPath,
  textFromDataUrl,
  toDataUrl,
} from '@/features/editor/lib/buffer/asset-data-url'

describe('mimeForPath', () => {
  it.each([
    ['a/b/logo.PNG', 'image/png'],
    ['pic.jpeg?v=2', 'image/jpeg'],
    ['icon.svg#frag', 'image/svg+xml'],
    ['site.css', 'text/css'],
    ['font.woff2', 'font/woff2'],
    ['notes.txt', null],
    ['noextension', null],
  ])('%s gives %s', (path, mime) => {
    expect(mimeForPath(path)).toBe(mime)
  })
})

describe('isImagePath', () => {
  it.each([
    ['a.png', true],
    ['a.svg', true],
    ['a.css', false],
    ['a.unknown', false],
  ])('%s gives %s', (path, expected) => {
    expect(isImagePath(path)).toBe(expected)
  })
})

describe('toDataUrl and textFromDataUrl', () => {
  it('encodes text mimes as percent-encoded utf-8 and decodes them back', () => {
    const url = toDataUrl('image/svg+xml', '<svg a="é"/>')
    expect(url.startsWith('data:image/svg+xml;charset=utf-8,')).toBe(true)
    expect(textFromDataUrl(url)).toBe('<svg a="é"/>')
  })

  it('encodes binary mimes as base64', () => {
    expect(toDataUrl('image/png', 'abc')).toBe(`data:image/png;base64,${btoa('abc')}`)
  })

  it.each([
    ['data:image/png;base64,YWJj'],
    ['data:image/png;charset=utf-8,abc'],
    ['https://example.com/a.svg'],
    ['data:text/css;charset=utf-8,%E0%A4%A'],
  ])('returns null for %s', (url) => {
    expect(textFromDataUrl(url)).toBeNull()
  })
})

describe('resolveAssetPath', () => {
  it.each([
    ['docs', 'img/a.png', 'docs/img/a.png'],
    ['docs/guide', '../img/a.png', 'docs/img/a.png'],
    ['docs', './a.png?x=1#y', 'docs/a.png'],
    ['docs', '/root/a.png', 'root/a.png'],
    ['', 'a.png', 'a.png'],
    ['docs', '../../../a.png', 'a.png'],
  ])('%j + %j gives %j', (dir, src, expected) => {
    expect(resolveAssetPath(dir, src)).toBe(expected)
  })
})

describe('isSelfLoading', () => {
  it.each([
    ['', true],
    ['#anchor', true],
    ['//cdn.example.com/a.png', true],
    ['https://example.com/a.png', true],
    ['data:image/png;base64,AA', true],
    ['img/a.png', false],
    ['./a.png', false],
    ['/a.png', false],
  ])('%j gives %s', (src, expected) => {
    expect(isSelfLoading(src)).toBe(expected)
  })
})
