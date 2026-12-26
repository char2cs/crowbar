import { useMemo, useState, type ReactNode } from 'react'
import { ChatHeaderSlotContext } from '@/features/agent/hooks/pane/chat-header-slot-context'

export function ChatHeaderSlotProvider({ children }: { children: ReactNode }) {
  const [element, setElement] = useState<HTMLElement | null>(null)
  const value = useMemo(() => ({ element, setElement }), [element, setElement])
  return <ChatHeaderSlotContext value={value}>{children}</ChatHeaderSlotContext>
}
