import { describe, expect, it } from 'vitest'
import {
  extensionAttachmentRef,
  parseAttachmentLang,
} from '@/features/agent/composer/plate/attachments/attachment-lang'

describe('parseAttachmentLang', () => {
  it.each([
    {
      name: 'a valid text-attachment tag',
      lang: 'text-attachment:AbC123xy',
      kind: 'text-attachment',
      id: 'AbC123xy',
    },
    {
      name: 'an extension attachment tag',
      lang: 'attachment:draw.sketch:b-1',
      kind: 'attachment',
      id: 'draw.sketch:b-1',
    },
  ])('parses $name', ({ lang, kind, id }) => {
    expect(parseAttachmentLang(lang)).toEqual({ kind, id })
  })

  it.each([
    { name: 'a bare text-attachment tag with no id', lang: 'text-attachment' },
    { name: 'an id shorter than 6 characters', lang: 'text-attachment:abc' },
    { name: 'an id with characters outside [A-Za-z0-9_-]', lang: 'text-attachment:abc def!' },
    { name: 'an extension attachment without a blob key', lang: 'attachment:draw.sketch' },
    { name: 'an extension attachment with a third part', lang: 'attachment:a:b:c' },
    { name: 'an unknown kind with a valid id', lang: 'sketch:AbC123xy' },
    { name: 'an unrelated language tag', lang: 'python' },
    { name: 'a wrong kind python with a valid id', lang: 'python:AbC123xy' },
    { name: 'null', lang: null },
    { name: 'undefined', lang: undefined },
  ])('rejects $name', ({ lang }) => {
    expect(parseAttachmentLang(lang)).toBeNull()
  })
})

describe('extensionAttachmentRef', () => {
  it.each([
    { lang: 'attachment:draw.sketch:b-1', expected: { typeId: 'draw.sketch', blobKey: 'b-1' } },
    { lang: 'text-attachment:AbC123xy', expected: null },
    { lang: null, expected: null },
  ])('reads $lang', ({ lang, expected }) => {
    expect(extensionAttachmentRef(lang)).toEqual(expected)
  })
})
