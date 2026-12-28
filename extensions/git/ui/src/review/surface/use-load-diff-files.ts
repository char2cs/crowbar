import type { FileDiffLoadedFiles, FileDiffMetadata } from '@pierre/diffs'
import { useCallback } from 'react'
import { getFileSides } from '@/review/gitcall/patch-api'

type FileSides = Awaited<ReturnType<typeof getFileSides>>

function toLoadedFiles(fileDiff: FileDiffMetadata, sides: FileSides): FileDiffLoadedFiles {
  if (sides.old == null || sides.new == null) {
    throw new Error(`cannot reveal unchanged lines of ${fileDiff.name}: a side is missing`)
  }
  return {
    oldFile: { name: fileDiff.prevName ?? fileDiff.name, contents: sides.old },
    newFile: { name: fileDiff.name, contents: sides.new },
  }
}

export function useLoadDiffFiles(wsId: string, commit: string | undefined) {
  return useCallback(
    async (fileDiff: FileDiffMetadata): Promise<FileDiffLoadedFiles> => {
      const target = { path: fileDiff.name, oldPath: fileDiff.prevName }
      return toLoadedFiles(fileDiff, await getFileSides({ wsId, commit }, target))
    },
    [wsId, commit],
  )
}
