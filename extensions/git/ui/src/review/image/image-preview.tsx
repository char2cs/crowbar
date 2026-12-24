import { useCallback } from 'react'
import { LoadingSpinner } from '@/review/control/loading-spinner'
import type { DiffScope } from '@/review/file/diff-scope'
import type { GitDiff } from '@/review/file/git-diff'
import { getReviewImages } from '@/review/gitcall/review-window-api'
import { useScopedRead } from '@/review/read/use-scoped-read'
import { ImageDiffViewer } from './image-diff-viewer'

interface ImagePreviewProps {
  file: GitDiff
  fileName: string
  scope: DiffScope
}

export function ImagePreview({ file, fileName, scope }: ImagePreviewProps) {
  const oldPath = file.old_path
  const read = useCallback(
    (at: DiffScope) => getReviewImages(at, fileName, oldPath),
    [fileName, oldPath],
  )
  const { value, loaded, failed } = useScopedRead(scope.wsId, scope.commit, read, null)
  if (failed) return <div className="rv-muted">Image unavailable</div>
  if (!loaded || !value) return <LoadingSpinner />
  if (value.too_large) return <div className="rv-muted">File side too large</div>
  const diff = {
    ...file,
    old_blob_base64: value.old_blob_base64 ?? undefined,
    new_blob_base64: value.new_blob_base64 ?? undefined,
  }
  return <ImageDiffViewer diff={diff} fileName={fileName} />
}
