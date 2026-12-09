import type { MouseEvent } from 'react'
import { useStore } from 'zustand'
import { XIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button'
import type { PaneClient } from '@/sdk/pane-client'
import { windowHeader } from './follow-window-header'

export type WindowControls = Pick<PaneClient, 'moveWindow' | 'closeWindow'>

const BARE = 'names'

export function useWindowRoom() {
  const inset = useStore(windowHeader, (s) => s.inset)
  const height = useStore(windowHeader, (s) => s.height)
  const close = useStore(windowHeader, (s) => s.close)
  return { inset, height, close }
}

export function moveFromBareGround(event: MouseEvent<HTMLElement>, controls: WindowControls) {
  const target = event.target
  const bare =
    target === event.currentTarget || (target instanceof Element && target.classList.contains(BARE))
  if (event.button === 0 && bare) controls.moveWindow()
}

export function WindowClose({ controls }: { controls: WindowControls }) {
  return (
    <Button
      variant="ghost"
      size="icon-xs"
      className="window-close"
      aria-label="Close window"
      tooltip="Close"
      tooltipSide="bottom"
      onClick={() => controls.closeWindow()}
    >
      <XIcon className="size-3.5" />
    </Button>
  )
}

export function WindowGrip({ controls }: { controls: WindowControls }) {
  const { height, close } = useWindowRoom()
  if (height <= 0) return null
  return (
    // react-doctor-disable-next-line no-static-element-interactions -- a window title bar drag region is pointer-only; the window moves by keyboard through the system
    <div
      className="window-grip"
      data-testid="window-grip"
      style={{ height }}
      onMouseDown={(event) => moveFromBareGround(event, controls)}
    >
      {close && <WindowClose controls={controls} />}
    </div>
  )
}
