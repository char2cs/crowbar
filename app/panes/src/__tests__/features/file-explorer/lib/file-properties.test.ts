import { describe, expect, it } from 'vitest'
import { fileProperties } from '@/features/file-explorer/lib/file-properties'

describe('fileProperties', () => {
  it.each([
    { path: '/a/b/main.rs', fileName: 'main.rs', type: 'rs' },
    { path: '/a/b/archive.tar.gz', fileName: 'archive.tar.gz', type: 'gz' },
    { path: '/a/b/Makefile', fileName: 'Makefile', type: 'No extension' },
    { path: '/a/b/trailing.', fileName: 'trailing.', type: 'No extension' },
  ])('describes $path', ({ path, fileName, type }) => {
    expect(fileProperties(path)).toEqual({ fileName, path, type })
  })
})
