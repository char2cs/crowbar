import { events } from '@crowbar/pane-sdk'
import type { CodeViewHandle } from '@pierre/diffs/react'
import { useCallback, useEffect, useImperativeHandle, useState, type Ref } from 'react'
import { REVIEW_CHANGED_EVENT } from '@/frame/review-changed-event'
import { STATUS_CHANGED_EVENT } from '@/frame/status-changed-event'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { PatchState } from '@/review/window/plan/patch-state'
import type { PatchWindowInputs } from '@/review/window/plan/patch-window-inputs'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import { ReviewPatchWindow } from './review-patch-window'

interface ReviewPatchWindowOptions extends PatchWindowInputs {
  signature: string
  items: readonly unknown[]
  surfaceRef?: Ref<ReviewCodeViewHandle>
}

function inputsOf(options: ReviewPatchWindowOptions): PatchWindowInputs {
  const { scope, active, placeholders, paths, lineCounts, viewedPaths, annotationsByPath } = options
  return { scope, active, placeholders, paths, lineCounts, viewedPaths, annotationsByPath }
}

function usePatchWindowEffects(
  patchWindow: ReviewPatchWindow,
  options: ReviewPatchWindowOptions,
): void {
  const { signature, items } = options
  const inputs = inputsOf(options)
  const { commit } = inputs.scope
  useEffect(() => patchWindow.reset(), [patchWindow, signature])
  useEffect(() => () => patchWindow.dispose(), [patchWindow])
  useEffect(() => patchWindow.syncPlaceholders(), [patchWindow, inputs.placeholders])
  useEffect(() => patchWindow.syncAnnotations(), [patchWindow, inputs.annotationsByPath])
  useEffect(() => patchWindow.syncCollapsed(), [patchWindow, inputs.viewedPaths])
  useEffect(() => patchWindow.runWindow(), [patchWindow, items, inputs.active])
  useEffect(() => {
    if (commit) return
    const stops = [REVIEW_CHANGED_EVENT, STATUS_CHANGED_EVENT].map((name) =>
      events.on(name, () => patchWindow.refreshReady()),
    )
    return () => stops.forEach((stop) => stop())
  }, [patchWindow, commit])
}

function usePatchWindowActions(patchWindow: ReviewPatchWindow) {
  const runWindow = useCallback(() => patchWindow.runWindow(), [patchWindow])
  const expandTruncated = useCallback(
    (path: string) => patchWindow.expandTruncated(path),
    [patchWindow],
  )
  const retryPatch = useCallback((path: string) => patchWindow.retry(path), [patchWindow])
  const revealThread = useCallback(
    (thread: ReviewThread) =>
      patchWindow.revealLine(thread.filePath, thread.lineNumber, thread.side),
    [patchWindow],
  )
  return { runWindow, expandTruncated, retryPatch, revealThread }
}

export function useReviewPatchWindow(options: ReviewPatchWindowOptions) {
  const { surfaceRef } = options
  const inputs = inputsOf(options)
  const [patchStates, setPatchStates] = useState<Record<string, PatchState>>({})
  const [patchWindow] = useState(() => new ReviewPatchWindow(inputs, setPatchStates))
  patchWindow.inputs = inputs

  const handleRef = useCallback(
    (handle: CodeViewHandle<ReviewThread, undefined> | null) => {
      patchWindow.handle = handle
    },
    [patchWindow],
  )

  useImperativeHandle(
    surfaceRef,
    () => ({
      revealLine: (path, lineNumber, side) => void patchWindow.revealLine(path, lineNumber, side),
      revealFile: (path) => void patchWindow.revealFile(path),
    }),
    [patchWindow],
  )

  usePatchWindowEffects(patchWindow, options)
  return { handleRef, patchStates, ...usePatchWindowActions(patchWindow) }
}
