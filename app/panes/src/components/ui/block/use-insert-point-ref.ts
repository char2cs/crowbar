import * as React from 'react'

import type { PointRef, TElement } from 'platejs'
import { useEditorRef } from 'platejs/react'

function release(ref: React.RefObject<PointRef | null>, pointRef: PointRef) {
  if (ref.current === pointRef) ref.current = null
  pointRef.unref()
}

export function useInsertPointRef(element: TElement) {
  const editor = useEditorRef()
  const insertPointRef = React.useRef<PointRef | null>(null)

  React.useEffect(() => {
    insertPointRef.current?.unref()
    insertPointRef.current = null

    const path = editor.api.findPath(element)
    const point = path && editor.api.before(path)
    if (!point) return

    const pointRef = editor.api.pointRef(point)
    insertPointRef.current = pointRef

    return () => release(insertPointRef, pointRef)
  }, [editor, element])

  return insertPointRef
}
