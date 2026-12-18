import { useMemo } from 'react'
import {
  discardPrompt,
  retractNewest,
  retryPrompt,
  sendPrompt,
  stopTurn,
} from '@/features/agent/stores/chat-outbox'
import type { PromptInput } from '@/features/agent/stores/prompt-input'
import type { PromptMoment } from '@/features/agent/api/prompt-moment'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { deliveryPending } from '@/features/agent/stores/lib/outbox'
import type { OutboxItem } from '@/features/agent/stores/lib/outbox-item'
import type { PromptActions } from '@/features/agent/transcript/rows/prompt-actions'

const NO_ITEMS: OutboxItem[] = []

export function useChatSend(
  wsId: string,
  chatId: string,
  acceptsDuring: readonly PromptMoment[],
  onEdit: (text: string) => void,
) {
  const outbox = useChatStore((s) => s.outbox[chatId] ?? NO_ITEMS)
  const sending = useChatStore((s) => deliveryPending(s.outbox[chatId], s.feeds[chatId]?.facts))
  const actions = useMemo<PromptActions>(
    () => ({
      retry: (requestId) => retryPrompt(wsId, chatId, requestId, acceptsDuring),
      edit: (requestId, text) => {
        discardPrompt(chatId, requestId)
        onEdit(text)
      },
    }),
    [wsId, chatId, acceptsDuring, onEdit],
  )
  return {
    queued: outbox.length,
    waiting: outbox.filter((item) => item.state === 'queued').length,
    sending,
    unsupported: outbox.some((item) => item.code === 'prompt_submit_unsupported'),
    actions,
    send: (input: Omit<PromptInput, 'acceptsDuring'>) =>
      sendPrompt(wsId, chatId, { ...input, acceptsDuring }),
    retract: () => retractNewest(wsId, chatId),
    withdraw: async () => {
      const text = await (retractNewest(wsId, chatId) ?? null)
      if (text === null) await stopTurn(wsId, chatId)
      return text
    },
  }
}
