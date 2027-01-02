import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { sendHeldQueue } from '@/features/agent/stores/sending/take-back/take-back'
import type { QueueHold } from '@/features/agent/stores/prompt/queue/queue-hold'
import { queueHoldWords } from '@/features/agent/trays/queue/queue-hold-words'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'

interface QueueHoldNoticeProps {
  wsId: string
  chatId: string
  hold: QueueHold
  offline?: boolean
}

export function QueueHoldNotice({ wsId, chatId, hold, offline }: QueueHoldNoticeProps) {
  const [isSending, setSending] = useState(false)
  const send = () => {
    setSending(true)
    void sendHeldQueue(wsId, chatId).finally(() => setSending(false))
  }
  return (
    <FailureNotice
      tone="warn"
      headline="Queued messages are waiting for you"
      hint={queueHoldWords(hold)}
      headlineTestId="agent-queue-held"
      actions={
        <Button size="sm" disabled={isSending || offline} onClick={send}>
          Send
        </Button>
      }
    />
  )
}
