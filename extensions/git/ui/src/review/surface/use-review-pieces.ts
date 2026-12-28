import { useCallback, useMemo } from 'react'
import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import { PieceList } from '@/review/piece/piece-list'
import { piecesOf } from '@/review/piece/pieces-of'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { isViewed, markOf } from '@/viewed/file-signature'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'
import { useMeasuredFiles } from './use-measured-files'

export function useReviewPieces(scope: DiffScope, files: readonly ListedFile[]) {
  const { marks, change } = useViewedMarks(scope.wsId)
  const { measure, measuredFile } = useMeasuredFiles(scope, files)
  const binaries = useMemo(() => files.filter((file) => file.isBinary), [files])
  const list = useMemo(() => {
    const texts = files.filter((file) => !file.isBinary)
    return new PieceList(
      texts.flatMap((file) =>
        piecesOf({ file: measuredFile(file), viewed: isViewed(marks, file) }),
      ),
    )
  }, [files, marks, measuredFile])

  const toggleViewed = useCallback(
    (piece: ReviewPiece) => {
      const listed = files.filter((file) => file.path === piece.file.path)
      change({ marks: listed.map(markOf), viewed: !piece.viewed })
    },
    [files, change],
  )

  return { binaries, list, measure, toggleViewed }
}
