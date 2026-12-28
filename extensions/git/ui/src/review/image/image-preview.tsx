import { useCallback } from 'react'
import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import { LoadingSpinner } from '@/review/control/loading-spinner'
import { getImages } from './images-api'
import { useScopedRead } from '@/review/read/use-scoped-read'
import { ImageDiffViewer } from './image-diff-viewer'

interface ImagePreviewProps {
  file: ListedFile
  scope: DiffScope
}

export function ImagePreview({ file, scope }: ImagePreviewProps) {
  const { path, oldPath } = file
  const read = useCallback((at: DiffScope) => getImages(at, { path, oldPath }), [path, oldPath])
  const { value, loaded, failed } = useScopedRead(scope.wsId, scope.commit, read, null)
  if (failed) return <div className="rv-muted">Image unavailable</div>
  if (!loaded || !value) return <LoadingSpinner />
  if (value.tooLarge) return <div className="rv-muted">File side too large</div>
  return <ImageDiffViewer file={file} images={value} />
}
