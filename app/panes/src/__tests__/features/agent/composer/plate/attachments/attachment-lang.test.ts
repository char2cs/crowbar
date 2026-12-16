import { describe, expect, it } from 'vitest'
import { parseAttachmentLang } from '@/features/agent/composer/plate/attachments/attachment-lang'

describe('parseAttachmentLang', () => {
  it.each([
    {
      name: 'a valid text-attachment tag',
      lang: 'text-attachment:AbC123xy',
      kind: 'text-attachment',
    },
    { name: 'a valid excalidraw tag', lang: 'excalidraw:AbC123xy', kind: 'excalidraw' },
  ])('parses $name', ({ lang, kind }) => {
    expect(parseAttachmentLang(lang)).toEqual({ kind, id: 'AbC123xy' })
  })

  it.each([
    { name: 'a bare text-attachment tag with no id', lang: 'text-attachment' },
    { name: 'a bare excalidraw tag with no id', lang: 'excalidraw' },
    { name: 'an id shorter than 6 characters', lang: 'text-attachment:abc' },
    { name: 'an id with characters outside [A-Za-z0-9_-]', lang: 'text-attachment:abc def!' },
    { name: 'an unrelated language tag', lang: 'python' },
    { name: 'a wrong kind python with a valid id', lang: 'python:AbC123xy' },
    { name: 'a wrong kind markdown with a valid id', lang: 'markdown:AbC123xy' },
    { name: 'null', lang: null },
    { name: 'undefined', lang: undefined },
  ])('rejects $name', ({ lang }) => {
    expect(parseAttachmentLang(lang)).toBeNull()
  })
})
