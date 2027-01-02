import type { ReactNode, Ref } from 'react'
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { CHAT_VIEW } from '@/features/agent/pane/state/pane-views'
import { cn } from '@/lib/styling/class-names'
import { isPhone } from '@/lib/shell/platform'

interface ChatColumnProps {
  view: Pick<PaneState['view'], 'presentation' | 'splitting'>
  ref?: Ref<HTMLDivElement>
  children: ReactNode
}

export function ChatColumn({ view, ref, children }: ChatColumnProps) {
  const touch = isPhone()
  const chatOnly = view.presentation === CHAT_VIEW
  const edgeToEdge = view.splitting || chatOnly || touch
  const inset = !touch && (view.splitting || !chatOnly)
  return (
    <div
      ref={ref}
      data-slot="chat-column"
      data-touch={touch || undefined}
      className={cn(
        'agent-chat-pane',
        'mx-auto flex min-h-0 w-full flex-1 flex-col',
        edgeToEdge ? 'max-w-none' : 'max-w-4xl',
        inset && 'px-4 pt-4',
      )}
    >
      {children}
    </div>
  )
}
