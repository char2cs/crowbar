import type { CodeViewLineSelection, SelectedLineRange } from '@pierre/diffs'
import { useCallback, useState } from 'react'
import type { NewThreadInput } from '@/review/thread/action/new-thread-input'
import type { ReviewThread } from '@/review/thread/review-thread'
import { pathOfPiece } from '@/review/piece/pieces-of'
import { toThreadSide } from '@/review/annotation/thread-annotation'
import type { ThreadActions } from '@/review/thread/action/thread-actions'

const DRAFT_THREAD_ID = '__crowbar-draft-thread__'

export function isDraftThread(thread: ReviewThread): boolean {
  return thread.id === DRAFT_THREAD_ID
}

function draftOf(path: string, range: SelectedLineRange): ReviewThread {
  const side = range.side ?? 'additions'
  const crossesSides = range.endSide != null && range.endSide !== side
  const startLine = crossesSides ? range.start : Math.min(range.start, range.end)
  const endLine = crossesSides ? range.start : Math.max(range.start, range.end)
  return {
    id: DRAFT_THREAD_ID,
    filePath: path,
    lineNumber: endLine,
    startLine,
    endLine,
    side: toThreadSide(side),
    messages: [],
    isResolved: false,
  }
}

function newThreadOf(draft: ReviewThread, body: string): NewThreadInput {
  return {
    filePath: draft.filePath,
    line: draft.lineNumber,
    startLine: draft.startLine,
    endLine: draft.endLine,
    side: draft.side,
    body,
  }
}

export function useThreadDraft(postThread: ThreadActions['postThread'], clearError: () => void) {
  const [draft, setDraft] = useState<ReviewThread | null>(null)

  const startDraft = useCallback(
    (path: string, range: SelectedLineRange) => {
      clearError()
      setDraft(draftOf(path, range))
    },
    [clearError],
  )

  const cancelDraft = useCallback(() => setDraft(null), [])

  const submitDraft = useCallback(
    async (body: string) => {
      if (draft == null) return
      const posted = await postThread(newThreadOf(draft, body))
      if (posted) setDraft(null)
    },
    [draft, postThread],
  )

  const onSelectedLinesChange = useCallback(
    (selection: CodeViewLineSelection | null) => {
      if (selection == null) return setDraft(null)
      startDraft(pathOfPiece(selection.id), selection.range)
    },
    [startDraft],
  )

  return { draft, startDraft, cancelDraft, submitDraft, onSelectedLinesChange }
}
