import { ChatCircle } from '@phosphor-icons/react'
import { Button } from '@/review/control/button'

interface FileThreadCountProps {
  count: number
  onReveal(): void
}

export function FileThreadCount({ count, onReveal }: FileThreadCountProps) {
  if (count <= 0) return null
  return (
    <Button
      variant="ghost"
      size="xs"
      pill
      aria-label={count === 1 ? '1 comment' : `${count} comments`}
      onClick={onReveal}
    >
      <ChatCircle />
      {count}
    </Button>
  )
}
