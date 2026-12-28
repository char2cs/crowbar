import { expect, it } from 'vitest'
import { FILES, ROOT } from '@/__tests__/__fixtures__/folders'
import { countViewed } from '@/changes/tree/folder/count-viewed'
import { markOf } from '@/viewed/file-signature'

it('counts the files under each folder that are viewed as they are now', () => {
  const marks = new Map([
    ['src/deep/a.ts', markOf(FILES[0]).signature],
    ['src/deep/b.ts', 'changed since'],
    ['src/c.ts', markOf(FILES[2]).signature],
  ])
  const [src] = ROOT.folders
  const [deep] = src.folders

  const counts = countViewed(ROOT, marks)

  expect([ROOT, src, deep].map((folder) => counts.get(folder))).toEqual([2, 2, 1])
})
