import { ArrowDownIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'

export function JumpToLatest({ onJump }: { onJump: () => void }) {
  return (
    <Button
      size="icon-sm"
      variant="secondary"
      className="jump-latest"
      aria-label="Jump to latest"
      onClick={onJump}
    >
      <ArrowDownIcon />
    </Button>
  )
}
