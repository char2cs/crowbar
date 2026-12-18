import { ChatCircle } from '@phosphor-icons/react'
import { Button } from '@/review/control/basic/button'

interface FileThreadCountProps {
  path: string
  count: number
  onReveal(path: string): void
}

export function FileThreadCount({ path, count, onReveal }: FileThreadCountProps) {
  if (count <= 0) return null
  return (
    <Button
      variant="ghost"
      size="xs"
      pill
      aria-label={count === 1 ? '1 comment' : `${count} comments`}
      onClick={() => onReveal(path)}
    >
      <ChatCircle />
      {count}
    </Button>
  )
}
