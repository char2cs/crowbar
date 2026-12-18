import { useCallback, useRef } from 'react'

const BEFORE_HISTORY = -1

interface Cursor {
  index: number
  stash: string
  query: string | null
}

function recallOlderFrom(cursor: Cursor, texts: string[], liveDraft: string): string | undefined {
  if (texts.length === 0) return undefined
  if (cursor.index === BEFORE_HISTORY) {
    cursor.stash = liveDraft
    cursor.index = 0
    return texts[texts.length - 1]
  }
  if (cursor.index >= texts.length - 1) return undefined
  cursor.index += 1
  return texts[texts.length - 1 - cursor.index]
}

function recallNewerFrom(cursor: Cursor, read: () => string[]): string | undefined {
  if (cursor.index === BEFORE_HISTORY) return undefined
  if (cursor.index === 0) {
    cursor.index = BEFORE_HISTORY
    return cursor.stash
  }
  cursor.index -= 1
  const texts = read()
  return texts[texts.length - 1 - cursor.index]
}

function searchOlderFrom(cursor: Cursor, texts: string[], typed: string): string | undefined {
  const query = (cursor.query ?? typed).trim().toLowerCase()
  const newestFirst = [...texts].reverse()
  const found = newestFirst.findIndex(
    (text, step) => step > cursor.index && text.toLowerCase().includes(query),
  )
  if (found < 0) return undefined
  if (cursor.index === BEFORE_HISTORY) cursor.stash = typed
  cursor.query = query
  cursor.index = found
  return newestFirst[found]
}

export function usePromptHistory(read: () => string[]) {
  const cursorRef = useRef<Cursor>({ index: BEFORE_HISTORY, stash: '', query: null })

  const reset = useCallback(() => {
    cursorRef.current.index = BEFORE_HISTORY
    cursorRef.current.query = null
  }, [])

  const recallOlder = useCallback(
    (liveDraft: string) => recallOlderFrom(cursorRef.current, read(), liveDraft),
    [read],
  )

  const recallNewer = useCallback(() => recallNewerFrom(cursorRef.current, read), [read])

  const searchOlder = useCallback(
    (typed: string) => searchOlderFrom(cursorRef.current, read(), typed),
    [read],
  )

  return { recallOlder, recallNewer, searchOlder, reset }
}
