import { useCallback, useEffect, useRef, useState } from 'react'
import type * as Monaco from 'monaco-editor'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { toEditorPosition, toEditorRange } from '../monaco/editor-conversions'
import { createRafCoalescer } from '../lib/selection/raf-coalescer'
import { isSelectionDragging } from '../lib/selection/selection-drag'

const SELECTION_DRAG_SYNC_MS = 100

const syncIntervalMs = () => (isSelectionDragging() ? SELECTION_DRAG_SYNC_MS : 0)

export function useCursorSync(manager: EditorHost['manager'], paneId: string) {
  const { setCursorAndSelection } = useEditorStateStore.use.actions()

  const flush = useCallback(() => {
    const editor = manager.getRawEditor(paneId) as Monaco.editor.IStandaloneCodeEditor | null
    const model = editor?.getModel()
    const position = editor?.getPosition()
    if (!editor || !model) return
    if (!position) return
    const selection = editor.getSelection()
    setCursorAndSelection(
      toEditorPosition(model, position),
      selection ? toEditorRange(model, selection) : undefined,
    )
  }, [manager, paneId, setCursorAndSelection])

  const flushRef = useRef(flush)
  flushRef.current = flush
  const [syncer] = useState(() =>
    createRafCoalescer(() => flushRef.current(), { minIntervalMs: syncIntervalMs }),
  )
  useEffect(() => () => syncer.cancel(), [syncer])

  return { schedule: syncer.schedule, flush: syncer.flush }
}
