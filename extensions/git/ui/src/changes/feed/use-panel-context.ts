import { panel } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'

export function usePanelContext(): ReturnType<typeof panel.context> {
  const [context, setContext] = useState(() => panel.context())
  useEffect(() => panel.onContextChange(setContext), [])
  return context
}
