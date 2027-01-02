import { useMemo, useState } from 'react'
import { retryPrompt, sendPrompt } from '@/features/agent/stores/sending/prompt-sender'
import { retractNewest, stopTurn } from '@/features/agent/stores/sending/take-back/take-back'
import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'
import { useChatStore } from '@/features/agent/stores/chat-store'
import {
  deliveryPending,
  hasUnsettled,
  pendingPromptMemo,
} from '@/features/agent/stores/sending/sending'
import type { PromptActions } from '@/features/agent/transcript/rows/message/prompt-actions'

async function withdrawNewest(wsId: string, chatId: string): Promise<string | null> {
  const text = await (retractNewest(wsId, chatId) ?? null)
  if (text === null) await stopTurn(wsId, chatId)
  return text
}

export function useChatSend(wsId: string, chatId: string, onEdit: (text: string) => void) {
  const isUnsettled = useChatStore((s) => hasUnsettled(s, chatId))
  const [promptPending] = useState(pendingPromptMemo)
  const sending = useChatStore((s) =>
    deliveryPending(
      s.sending[chatId]?.filter((item) => !item.carried),
      s.feeds[chatId]?.facts,
      promptPending,
    ),
  )
  const unsupported = useChatStore(
    (s) => s.refused[chatId]?.failure.code === 'prompt_submit_unsupported',
  )
  const actions = useMemo<PromptActions>(
    () => ({
      retry: (requestId) => retryPrompt(wsId, chatId, requestId),
      edit: (_requestId, text) => onEdit(text),
    }),
    [wsId, chatId, onEdit],
  )
  return {
    isUnsettled,
    sending,
    unsupported,
    actions,
    send: (input: PromptInput) => sendPrompt(wsId, chatId, input),
    retract: () => retractNewest(wsId, chatId),
    withdraw: () => withdrawNewest(wsId, chatId),
  }
}
