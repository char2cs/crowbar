import { PatchDiff } from '@pierre/diffs/react'
import type { FileDiffOptions } from '@pierre/diffs/react'
import { useEffect, useMemo, useState } from 'react'
import { getReviewPatch } from '@/review/api/review-window-api'
import { sliceThreadPatch } from '@/review/thread/model/review-thread-snippet'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { useThemeType } from '@/review/theme/use-theme-type'

const OPTIONS: FileDiffOptions<undefined, undefined> = {
  diffStyle: 'unified',
  disableFileHeader: true,
  overflow: 'scroll',
  hunkSeparators: 'simple',
}

type Snippet = { patch: string | null } | { failed: true } | null

interface ReviewThreadSnippetProps {
  wsId: string
  thread: ReviewThread
}

type ThreadAnchor = Pick<ReviewThread, 'filePath' | 'side' | 'lineNumber' | 'startLine'>

function loadSnippet(wsId: string, anchor: ThreadAnchor): Promise<Snippet> {
  return getReviewPatch({ wsId }, anchor.filePath).then(
    ({ patch }): Snippet => ({ patch: sliceThreadPatch(patch, anchor) }),
    (): Snippet => ({ failed: true }),
  )
}

function useSnippet(wsId: string, thread: ReviewThread): Snippet {
  const { filePath, side, lineNumber, startLine } = thread
  const [snippet, setSnippet] = useState<Snippet>(null)
  useEffect(() => {
    const controller = new AbortController()
    const anchor = { filePath, side, lineNumber, startLine }
    void loadSnippet(wsId, anchor).then(
      (loaded) => !controller.signal.aborted && setSnippet(loaded),
    )
    return () => controller.abort()
  }, [wsId, filePath, side, lineNumber, startLine])
  return snippet
}

export function ReviewThreadSnippet({ wsId, thread }: ReviewThreadSnippetProps) {
  const { side, lineNumber, startLine } = thread
  const snippet = useSnippet(wsId, thread)
  const themeType = useThemeType()
  const options = useMemo(() => ({ ...OPTIONS, themeType }), [themeType])
  const selected = useMemo(
    () => ({
      start: Math.min(startLine || lineNumber, lineNumber),
      end: lineNumber,
      side: side === 'old' ? ('deletions' as const) : ('additions' as const),
    }),
    [side, lineNumber, startLine],
  )

  if (snippet === null) return null
  if ('failed' in snippet) return <p className="rv-snippet-error">Couldn’t load these lines.</p>
  if (snippet.patch === null) return null
  return (
    <div className="rv-snippet" data-testid="review-thread-snippet">
      <PatchDiff patch={snippet.patch} options={options} selectedLines={selected} />
    </div>
  )
}
