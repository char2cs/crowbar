import type { FileDiffLoadedFiles, FileDiffMetadata } from '@pierre/diffs'
import { useCallback } from 'react'
import { getReviewFileSides } from '@/review/gitcall/review-window-api'

interface FileSides {
  old: string | null | undefined
  new: string | null | undefined
}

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
    async (fileDiff: FileDiffMetadata): Promise<FileDiffLoadedFiles> =>
      toLoadedFiles(
        fileDiff,
        await getReviewFileSides({ wsId, commit }, fileDiff.name, fileDiff.prevName),
      ),
    [wsId, commit],
  )
}
