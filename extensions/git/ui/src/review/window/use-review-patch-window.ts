import type { CodeViewHandle } from '@pierre/diffs/react'
import {
  useCallback,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useMemo,
  useState,
  type Ref,
} from 'react'
import { followComputer } from '@/frame/follow-computer'
import { followStatus } from '@/frame/follow-status'
import type { ListedFile } from '@/listing/listed-file'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import type { ScrollMemory } from '@/review/scroll/scroll-memory'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { PatchState } from '@/review/window/plan/patch-state'
import type { PatchWindowInputs } from '@/review/window/plan/patch-window-inputs'
import { ReviewPatchWindow } from './review-patch-window'

interface ReviewPatchWindowOptions extends PatchWindowInputs {
  scrollMemory: ScrollMemory
  surfaceRef?: Ref<ReviewCodeViewHandle>
  onMeasured(file: ListedFile): void
}

type PatchStates = Record<string, PatchState>

function createPatchWindow(
  { scope, scrollMemory, onMeasured }: ReviewPatchWindowOptions,
  onStates: (states: PatchStates) => void,
): ReviewPatchWindow {
  const key = `${scope.wsId}\u0000${scope.commit ?? ''}`
  const onPlace = scrollMemory.remember.bind(scrollMemory, key)
  return new ReviewPatchWindow({ onStates, onMeasured, onPlace }, scrollMemory.recall(key))
}

function usePatchWindowInputs(patchWindow: ReviewPatchWindow, options: PatchWindowInputs): void {
  const { active, list, complete, annotationsByPath } = options
  const { wsId, commit } = options.scope
  useLayoutEffect(() => {
    patchWindow.update({ scope: { wsId, commit }, active, list, complete, annotationsByPath })
  }, [patchWindow, wsId, commit, active, list, complete, annotationsByPath])
  useEffect(() => () => patchWindow.dispose(), [patchWindow])
  useEffect(() => {
    const refresh = () => patchWindow.refresh()
    return commit ? followComputer(refresh) : followStatus(wsId, refresh)
  }, [patchWindow, wsId, commit])
}

export function useReviewPatchWindow(options: ReviewPatchWindowOptions) {
  const [patchStates, setPatchStates] = useState<PatchStates>({})
  const [patchWindow] = useState(() => createPatchWindow(options, setPatchStates))
  const actions = useMemo(
    () => ({
      scrolled: () => patchWindow.scrolled(),
      retry: (id: string) => patchWindow.retry(id),
      reveal: patchWindow.reveal.bind(patchWindow),
    }),
    [patchWindow],
  )
  const handleRef = useCallback(
    (handle: CodeViewHandle<ReviewThread, undefined> | null) => {
      patchWindow.handle = handle
    },
    [patchWindow],
  )
  useImperativeHandle(
    options.surfaceRef,
    () => ({
      revealLine: (path, number, side) => actions.reveal({ path, line: { number, side } }),
      revealFile: (path) => actions.reveal({ path }),
    }),
    [actions],
  )
  usePatchWindowInputs(patchWindow, options)
  return { handleRef, patchStates, ...actions }
}
