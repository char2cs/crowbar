import { useStore } from 'zustand'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { windowHeader } from './follow-window-header'
import { useWindowDrag } from './use-window-drag'
import { WindowClose } from './window-close'

export function useWindowRoom() {
  const inset = useStore(windowHeader, (s) => s.inset)
  const height = useStore(windowHeader, (s) => s.height)
  const close = useStore(windowHeader, (s) => s.close)
  return { inset, height, close }
}

export function WindowGrip({
  controls,
}: {
  controls: Pick<PaneClient, 'moveWindow' | 'closeWindow'>
}) {
  const { height, close } = useWindowRoom()
  const drag = useWindowDrag(controls)
  if (height <= 0) return null
  return (
    <div ref={drag} className="window-grip" data-testid="window-grip" style={{ height }}>
      {close && <WindowClose controls={controls} />}
    </div>
  )
}
