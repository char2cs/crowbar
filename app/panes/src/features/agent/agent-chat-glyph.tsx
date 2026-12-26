import { ChatGlyph } from '@/components/ui/chat/chat-glyph'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { cn } from '@/lib/styling/class-names'

interface AgentChatGlyphProps {
  providerIcon: string
  working: boolean
  className?: string
}

export function AgentChatGlyph({ providerIcon, working, className }: AgentChatGlyphProps) {
  if (working) {
    return <FlickerSpinner className={cn('size-4', className)} />
  }
  return <ChatGlyph svg={providerIcon} className={className} />
}
