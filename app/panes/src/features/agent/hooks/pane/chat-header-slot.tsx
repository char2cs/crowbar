import { use } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/hooks/chat-header-slot.tsx
import { IS_MOBILE } from '@/lib/bridge/platform'
import { cn } from '@/lib/styling/class-names'
import { ChatHeaderSlotContext } from '@/features/agent/hooks/pane/chat-header-slot-context'
=======
import { IS_MOBILE } from '@/lib/bridge/platform'
import { cn } from '@/lib/styling/class-names'
import { ChatHeaderSlotContext } from '@/features/agent/hooks/pane/chat-header-slot-context'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/hooks/pane/chat-header-slot.tsx

export function ChatHeaderSlot() {
  const slot = use(ChatHeaderSlotContext)
  return (
    <div
      ref={slot?.setElement}
      className={cn('flex shrink-0 items-center gap-2', IS_MOBILE && 'empty:hidden')}
    />
  )
}

export function useChatHeaderSlotElement(): HTMLElement | null {
  return use(ChatHeaderSlotContext)?.element ?? null
}
