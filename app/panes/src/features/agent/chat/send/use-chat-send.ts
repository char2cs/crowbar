import { useMemo, useState } from 'react'
import {
  discardPrompt,
  retractNewest,
  retryPrompt,
  sendPrompt,
  stopTurn,
} from '@/features/agent/stores/outbox/chat-outbox'
import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { deliveryPending, pendingPromptMemo } from '@/features/agent/stores/outbox/outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { PromptActions } from '@/features/agent/transcript/rows/message/prompt-actions'

const NO_ITEMS: OutboxItem[] = []

const editAction =
  (chatId: string, onEdit: (text: string) => void) => (requestId: string, text: string) => {
    discardPrompt(chatId, requestId)
    onEdit(text)
  }

async function withdrawNewest(wsId: string, chatId: string): Promise<string | null> {
  const text = await (retractNewest(wsId, chatId) ?? null)
  if (text === null) await stopTurn(wsId, chatId)
  return text
}

export function useChatSend(
  wsId: string,
  chatId: string,
  acceptsDuring: readonly PromptMoment[],
  onEdit: (text: string) => void,
) {
  const outbox = useChatStore((s) => s.outbox[chatId] ?? NO_ITEMS)
  const [promptPending] = useState(pendingPromptMemo)
  const sending = useChatStore((s) =>
    deliveryPending(
      s.outbox[chatId]?.filter((item) => !item.carried),
      s.feeds[chatId]?.facts,
      promptPending,
    ),
  )
  const actions = useMemo<PromptActions>(
    () => ({
      retry: (requestId) => retryPrompt(wsId, chatId, requestId, acceptsDuring),
      edit: editAction(chatId, onEdit),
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
    withdraw: () => withdrawNewest(wsId, chatId),
  }
}
