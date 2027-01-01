import { describe, expect, it } from 'vitest'
import { unsentFilesNote, unsentFilesRefusal } from '@/features/agent/chat/send/unsent-files'

describe.each([
  ['the note', unsentFilesNote],
  ['the refusal', unsentFilesRefusal],
])('%s about files that are not sent', (_name, words) => {
  it('names each of them', () => {
    const files = [new File(['x'], 'a.txt'), { path: '/tmp/b.png', name: 'b.png' }]
    expect(words(files)).toContain('a.txt, b.png')
  })

  it.each([[undefined], [[]]])('says nothing without files: %j', (files) => {
    expect(words(files)).toBeUndefined()
  })
})
