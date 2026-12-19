<<<<<<< HEAD:app/panes/src/features/agent/trays/send-failure-tray.tsx
import { Button } from '@/components/ui/button/button'
import { discardPrompt, retryPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { describeSendFailure } from '@/features/agent/trays/failure/send-failure'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'
=======
import { Button } from '@/components/ui/button/button'
import { discardPrompt, retryPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { describeSendFailure } from '@/features/agent/trays/failure/send-failure'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/trays/failure/send-failure-tray.tsx

function SendFailureButtons({
  chatId,
  item,
  final,
  onEdit,
}: {
  chatId: string
  item: OutboxItem
  final: boolean
  onEdit: (text: string) => void
}) {
  const edit = () => {
    discardPrompt(chatId, item.requestId)
    onEdit(item.text)
  }
  const discard = () => discardPrompt(chatId, item.requestId)
  const retry = () => retryPrompt(item.wsId, chatId, item.requestId, item.acceptsDuring)
  return (
    <>
      <Button size="sm" variant="outline" className="bg-background" onClick={edit}>
        Edit
      </Button>
      <Button size="sm" variant="outline" className="bg-background" onClick={discard}>
        Discard
      </Button>
      {!final && (
        <Button size="sm" onClick={retry}>
          Retry
        </Button>
      )}
    </>
  )
}

export function SendFailureTray({
  chatId,
  item,
  onEdit,
}: {
  chatId: string
  item: OutboxItem | undefined
  onEdit: (text: string) => void
}) {
  if (!item) return null
  const { headline, hint, final } = describeSendFailure(item)
  const buttons = <SendFailureButtons chatId={chatId} item={item} final={final} onEdit={onEdit} />
  return (
    <FailureNotice
      tone="danger"
      headline={headline}
      hint={hint}
      headlineTestId="agent-send-failure"
      actions={buttons}
    />
  )
}
