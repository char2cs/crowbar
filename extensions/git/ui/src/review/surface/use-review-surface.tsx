import type { CodeViewItem } from '@pierre/diffs'
import { useCallback, useMemo } from 'react'
import { useReviewAnnotations } from '@/review/annotation/use-review-annotations'
import { reviewCodeViewOptions } from '@/review/code/review-code-view-options'
import type { ReviewCodeViewProps } from '@/review/code/review-code-view-props'
import { FileHeader } from '@/review/header/file-header'
import type { FileHeaderActions } from '@/review/header/file-header-actions'
import type { PieceList } from '@/review/piece/piece-list'
import { isDraftThread } from '@/review/thread/composer/use-thread-draft'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { PatchState } from '@/review/window/plan/patch-state'
import { useReviewPatchWindow } from '@/review/window/use-review-patch-window'
import { useFileHeaderHeight } from './use-file-header-height'
import { useLoadDiffFiles } from './use-load-diff-files'
import { useReviewPieces } from './use-review-pieces'

interface OptionsSource {
  wsId: string
  commit: string | undefined
  diffStyle: 'split' | 'unified'
  headerHeight: number
}

interface HeaderSource extends FileHeaderActions {
  list: PieceList
  patchStates: Readonly<Record<string, PatchState>>
}

function threadsIn(item: CodeViewItem<ReviewThread>): ReviewThread[] {
  const threads = (item.annotations ?? []).map((annotation) => annotation.metadata)
  return threads.filter((thread) => !isDraftThread(thread))
}

function useHeaderRenderer({ list, patchStates, toggleViewed, reveal, retry }: HeaderSource) {
  const actions = useMemo(() => ({ toggleViewed, reveal, retry }), [toggleViewed, reveal, retry])
  return useCallback(
    (item: CodeViewItem<ReviewThread>) => {
      const piece = list.get(item.id)
      if (!piece || item.type !== 'diff') return null
      return (
        <FileHeader
          piece={piece}
          diff={item.fileDiff}
          threads={threadsIn(item)}
          state={patchStates[item.id]}
          actions={actions}
        />
      )
    },
    [list, patchStates, actions],
  )
}

function useSurfaceOptions({ wsId, commit, diffStyle, headerHeight }: OptionsSource) {
  const loadDiffFiles = useLoadDiffFiles(wsId, commit)
  return useMemo(
    () => reviewCodeViewOptions(diffStyle, loadDiffFiles, headerHeight),
    [diffStyle, loadDiffFiles, headerHeight],
  )
}

export function useReviewSurface(props: ReviewCodeViewProps) {
  const { wsId, commit, files, complete, scrollMemory, surfaceRef } = props
  const { isActivePane = true, diffStyle = 'split' } = props
  const scope = { wsId, commit }
  const { binaries, list, measure, toggleViewed } = useReviewPieces(scope, files)
  const annotations = useReviewAnnotations({ wsId })
  const { annotationsByPath } = annotations
  const patchWindow = useReviewPatchWindow({
    scope,
    active: isActivePane,
    list,
    complete,
    annotationsByPath,
    scrollMemory,
    surfaceRef,
    onMeasured: measure,
  })
  const { patchStates, reveal, retry } = patchWindow
  const headerHeight = useFileHeaderHeight()
  const options = useSurfaceOptions({ wsId, commit, diffStyle, headerHeight })
  const renderHeader = useHeaderRenderer({ list, patchStates, toggleViewed, reveal, retry })
  return { binaries, annotations, patchWindow, options, headerHeight, renderHeader }
}
