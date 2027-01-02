import { Button } from '@/components/ui/button/button'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { dismissRefusal } from '@/features/agent/stores/sending/prompt-sender'
import { describeSendFailure } from '@/features/agent/trays/failure/send-failure'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'

export function SendFailureTray({ chatId }: { chatId: string }) {
  const failure = useChatStore((s) => s.refused[chatId]?.failure)
  if (!failure) return null
  return (
    <FailureNotice
      tone="danger"
      {...describeSendFailure(failure)}
      headlineTestId="agent-send-failure"
      actions={
        <Button
          size="sm"
          variant="outline"
          className="bg-background"
          onClick={() => dismissRefusal(chatId)}
        >
          Dismiss
        </Button>
      }
    />
  )
}
