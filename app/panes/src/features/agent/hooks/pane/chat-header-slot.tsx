import { use } from 'react'
import { isPhone } from '@/lib/shell/platform'
import { cn } from '@/lib/styling/class-names'
import { ChatHeaderSlotContext } from '@/features/agent/hooks/pane/chat-header-slot-context'

export function ChatHeaderSlot() {
  const slot = use(ChatHeaderSlotContext)
  const touch = isPhone()
  return (
    <div
      ref={slot?.setElement}
      className={cn('flex shrink-0 items-center gap-2', touch && 'empty:hidden')}
    />
  )
}

export function useChatHeaderSlotElement(): HTMLElement | null {
  return use(ChatHeaderSlotContext)?.element ?? null
}
