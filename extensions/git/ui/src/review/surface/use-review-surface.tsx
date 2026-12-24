import type { CodeViewItem } from '@pierre/diffs'
import { useCallback, useMemo } from 'react'
import type { ReviewThread } from '@/review/thread/review-thread'
import { FileHeaderMeta } from '@/review/header/file-header-meta'
import { reviewCodeViewOptions } from '@/review/code/review-code-view-options'
import type { ReviewCodeViewProps } from '@/review/code/review-code-view-props'
import { useLoadDiffFiles } from './use-load-diff-files'
import { useReviewAnnotations } from '@/review/annotation/use-review-annotations'
import { useReviewItems } from './use-review-items'
import { useReviewPatchWindow } from '@/review/window/use-review-patch-window'
import { useReviewSurfaceModel } from './use-review-surface-model'
import { useSurfaceScroller } from './use-surface-scroller'

type Model = ReturnType<typeof useReviewSurfaceModel>
type Annotations = ReturnType<typeof useReviewAnnotations>
type PatchWindow = ReturnType<typeof useReviewPatchWindow>

function modesOf(item: CodeViewItem<ReviewThread>) {
  if (item.type !== 'diff') return {}
  return { prevMode: item.fileDiff.prevMode, mode: item.fileDiff.mode }
}

function useHeaderRenderer(model: Model, annotations: Annotations, patchWindow: PatchWindow) {
  const { viewedPaths, toggleViewed } = model
  const { threadCounts, threadsFor } = annotations
  const { patchStates, expandTruncated, retryPatch, revealThread } = patchWindow
  const revealFirstThread = useCallback(
    (path: string) => {
      const [first] = threadsFor(path)
      if (first != null) void revealThread(first)
    },
    [revealThread, threadsFor],
  )
  return useCallback(
    (item: CodeViewItem<ReviewThread>) => (
      <FileHeaderMeta
        {...modesOf(item)}
        path={item.id}
        viewed={viewedPaths.has(item.id)}
        threadCount={threadCounts[item.id] ?? 0}
        state={patchStates[item.id]}
        onToggleViewed={toggleViewed}
        onRevealThread={revealFirstThread}
        onExpand={expandTruncated}
        onRetry={retryPatch}
      />
    ),
    [
      viewedPaths,
      threadCounts,
      patchStates,
      toggleViewed,
      revealFirstThread,
      expandTruncated,
      retryPatch,
    ],
  )
}

function useSurfaceOptions(
  wsId: string,
  commit: string | undefined,
  diffStyle: 'split' | 'unified',
) {
  const loadDiffFiles = useLoadDiffFiles(wsId, commit)
  return useMemo(() => reviewCodeViewOptions(diffStyle, loadDiffFiles), [diffStyle, loadDiffFiles])
}

export function useReviewSurface(props: ReviewCodeViewProps) {
  const { wsId, commit, files, outline, scrollMemory, surfaceRef } = props
  const { isActivePane = true, diffStyle = 'split' } = props
  const model = useReviewSurfaceModel(wsId, files, outline)
  const annotations = useReviewAnnotations({ wsId })
  const { annotationsByPath } = annotations
  const { viewedPaths, placeholders } = model
  const { items, paths, signature, lineCounts } = useReviewItems(
    placeholders,
    annotationsByPath,
    viewedPaths,
  )
  const patchWindow = useReviewPatchWindow({
    scope: { wsId, commit },
    active: isActivePane,
    placeholders,
    paths,
    lineCounts,
    viewedPaths,
    annotationsByPath,
    signature,
    items,
    surfaceRef,
  })
  const scrollKey = `${wsId}\u0000${commit ?? ''}`
  const markScroller = useSurfaceScroller(scrollKey, items.length, scrollMemory)
  const options = useSurfaceOptions(wsId, commit, diffStyle)
  const renderHeaderMetadata = useHeaderRenderer(model, annotations, patchWindow)

  return {
    model,
    annotations,
    items,
    signature,
    patchWindow,
    markScroller,
    options,
    renderHeaderMetadata,
  }
}
