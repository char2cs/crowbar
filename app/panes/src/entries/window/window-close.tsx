import { XIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import type { PaneClient } from '@/sdk/pane/pane-client'

export function WindowClose({ controls }: { controls: Pick<PaneClient, 'closeWindow'> }) {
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
