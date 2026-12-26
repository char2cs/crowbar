import { compactChat } from '@/features/agent/api/chat/agent-chat-commands'
import { report } from '@/lib/errors/report'

export function offeredCompact(wsId: string, chatId: string, availability: 'offered' | 'withheld') {
  if (availability === 'withheld') return undefined
  return () =>
    void compactChat(wsId, chatId).catch((error: unknown) =>
      report(error, { action: 'Couldn’t compact the chat' }),
    )
}
