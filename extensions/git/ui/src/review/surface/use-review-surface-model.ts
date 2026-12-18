import type { FileDiffMetadata } from '@pierre/diffs'
import { useCallback, useMemo } from 'react'
import { useReviewViewed } from '@/review/viewed/use-review-viewed'
import { buildPlaceholderFileDiff, partitionReviewFiles } from '@/review/window/patch/review-placeholder'
import { isFileViewed } from '@/review/viewed/review-viewed'
import type { FileOutline } from '@/review/file/file-outline'
import type { GitDiff } from '@/review/file/git-diff'
import type { FileViewedChange } from '@/review/header/file-viewed-change'

export function useReviewSurfaceModel(
  wsId: string,
  files: readonly GitDiff[],
  outline: readonly FileOutline[],
) {
  const entries = useMemo(() => partitionReviewFiles(files, outline), [files, outline])
  const diffEntries = useMemo(() => entries.filter((entry) => entry.kind === 'diff'), [entries])
  const binaries = useMemo(() => entries.filter((entry) => entry.kind !== 'diff'), [entries])
  const { viewed, markViewed, unmarkViewed } = useReviewViewed(wsId)

  const viewedPaths = useMemo(
    () =>
      new Set(
        diffEntries.filter((entry) => isFileViewed(viewed, entry.file)).map((entry) => entry.path),
      ),
    [diffEntries, viewed],
  )

  const placeholders = useMemo(
    () =>
      new Map<string, FileDiffMetadata>(
        diffEntries.map((entry) => [
          entry.path,
          buildPlaceholderFileDiff(entry.file, entry.outline),
        ]),
      ),
    [diffEntries],
  )

  const toggleViewed = useCallback(
    ({ path, viewed: next }: FileViewedChange) => {
      const file = entries.find((entry) => entry.path === path)?.file
      if (file == null) return
      const apply = next ? markViewed : unmarkViewed
      apply([file])
    },
    [entries, markViewed, unmarkViewed],
  )

  return { binaries, viewedPaths, placeholders, toggleViewed }
}
