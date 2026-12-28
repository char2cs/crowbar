import { expect, it } from 'vitest'
import { FILES, ROOT } from '@/__tests__/__fixtures__/folders'
import { marksUnder } from '@/changes/tree/folder/marks-under'
import { markOf } from '@/viewed/file-signature'

it('names every file under a folder with its signature', () => {
  expect(marksUnder(ROOT.folders[0])).toEqual([FILES[2], FILES[0], FILES[1]].map(markOf))
})
