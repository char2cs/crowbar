import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'
import { unansweredWords } from '@/features/agent/trays/failure/unanswered-words'
import { UnansweredRow } from '@/features/agent/trays/failure/unanswered-row'

interface UnansweredTrayProps {
  wsId: string
  chatId: string
  sends: UnansweredSend[]
  onEdit: (message: QueuedMessage) => void
  offline?: boolean
}

export function UnansweredTray({ wsId, chatId, sends, onEdit, offline }: UnansweredTrayProps) {
  if (sends.length === 0) return null
  return (
    <>
      <FailureNotice tone="warn" {...unansweredWords(sends)} />
      <section className="tray-section" data-testid="agent-unanswered-tray">
        <ul className="tray-list">
          {sends.map((send) => (
            <UnansweredRow
              key={send.requestId}
              wsId={wsId}
              chatId={chatId}
              send={send}
              onEdit={onEdit}
              offline={offline}
            />
          ))}
        </ul>
      </section>
    </>
  )
}
