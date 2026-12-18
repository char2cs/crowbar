import { useCallback } from 'react'
import { answerTerminalWait } from '@/features/agent/api/chat/agent-chat-commands'
import { report } from '@/lib/errors/report'

export function useAnswerTerminalWait(wsId: string, chatId: string) {
  return useCallback(
    (answerId: string) => {
      answerTerminalWait(wsId, chatId, answerId).catch((err: unknown) =>
        report(err, { action: "Couldn't send that answer" }),
      )
    },
    [wsId, chatId],
  )
}
