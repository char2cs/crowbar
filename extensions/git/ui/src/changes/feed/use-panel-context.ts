import { panel } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'

export function usePanelContext(): ReturnType<typeof panel.context> {
  const [context, setContext] = useState(() => panel.context())
  useEffect(() => {
    const stop = panel.onContextChange(setContext)
    setContext(panel.context())
    return stop
  }, [])
  return context
}
