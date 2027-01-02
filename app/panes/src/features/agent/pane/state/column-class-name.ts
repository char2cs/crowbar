import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { CHAT_VIEW } from '@/features/agent/pane/state/pane-views'
import { cn } from '@/lib/styling/class-names'
import { isPhone } from '@/lib/shell/platform'

type ColumnView = Pick<PaneState['view'], 'presentation' | 'splitting'>

export function columnClassName({ presentation, splitting }: ColumnView): string {
  const touch = isPhone()
  const chatOnly = presentation === CHAT_VIEW
  const edgeToEdge = splitting || chatOnly || touch
  const inset = !touch && (splitting || !chatOnly)
  return cn(
    'agent-chat-pane',
    'mx-auto flex min-h-0 w-full flex-1 flex-col',
    edgeToEdge ? 'max-w-none' : 'max-w-4xl',
    inset && 'px-4 pt-4',
  )
}
