import { describe, expect, it } from 'vitest'
import { decodeFileContent } from '@/lib/api/document/file-content-encoding'

describe('decodeFileContent', () => {
  it.each([
    ['plain text without an encoding', { content: 'héllo' }, 'héllo'],
    ['plain text under an unknown encoding', { content: 'abc', encoding: 'utf8' }, 'abc'],
    ['base64 content', { content: btoa('bytes'), encoding: 'base64' }, 'bytes'],
  ])('decodes %s', (_name, payload, expected) => {
    expect(decodeFileContent(payload)).toBe(expected)
  })
})
