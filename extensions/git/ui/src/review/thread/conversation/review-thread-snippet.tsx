import { PatchDiff } from '@pierre/diffs/react'
import type { FileDiffOptions } from '@pierre/diffs/react'
import { useEffect, useMemo, useState } from 'react'
import { getExcerpt } from '@/review/gitcall/patch-api'
import type { ReviewThread } from '@/review/thread/review-thread'
import { useThemeType } from '@/review/use-theme-type'

const OPTIONS: FileDiffOptions<undefined, undefined> = {
  diffStyle: 'unified',
  disableFileHeader: true,
  overflow: 'scroll',
  hunkSeparators: 'simple',
}

type Snippet = { patch: string } | { failed: true } | null

interface ReviewThreadSnippetProps {
  wsId: string
  thread: ReviewThread
}

type ThreadAnchor = Pick<ReviewThread, 'filePath' | 'side' | 'lineNumber' | 'startLine'>

function loadSnippet(wsId: string, anchor: ThreadAnchor): Promise<Snippet> {
  const { filePath, side, startLine, lineNumber: line } = anchor
  return getExcerpt({ wsId }, filePath, { side, startLine, line }).then(
    (patch): Snippet => ({ patch }),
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
  if (snippet.patch === '') return null
  return (
    <div className="rv-snippet" data-testid="review-thread-snippet">
      <PatchDiff patch={snippet.patch} options={options} selectedLines={selected} />
    </div>
  )
}
