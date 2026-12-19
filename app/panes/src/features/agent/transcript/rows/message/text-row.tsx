import { memo, useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/rows/text-row.tsx
import { cn } from '@/lib/styling/class-names'
import { Button } from '@/components/ui/button/button'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { useLiveText } from '@/features/agent/hooks/chat/use-chat-feed'
import { turnTimestampLabel, turnTimeTitle } from '@/features/agent/lib/turn/turn-time'
=======
import { cn } from '@/lib/styling/class-names'
import { Button } from '@/components/ui/button/button'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { useLiveText } from '@/features/agent/hooks/chat/use-chat-feed'
import { turnTimestampLabel, turnTimeTitle } from '@/features/agent/lib/turn/turn-time'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/rows/message/text-row.tsx
import { CopyIcon } from '@/features/agent/shared/agent-icons'
import { fuller } from '@/features/agent/stores/fold/fold-live'
import type { TextItem } from '@/features/agent/stores/item/kind/text-item'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { MessageBoundary } from '@/features/agent/transcript/rows/message-boundary'
import { toast } from '@/features/window/stores/notice/toast-store'

const COPY_ICON_SIZE = 12

async function copyTurn(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success('Copied to clipboard')
  } catch {
    toast.error('Could not copy to clipboard')
  }
}

function LiveText({ chatId, item }: { chatId: string; item: TextItem }) {
  const live = useLiveText(chatId, item.messageId, 'answer')
  const text = item.settled ? item.text : fuller(item.text, live ?? '')
  return (
    <MarkdownMessage settled={item.settled} className="break-words">
      {text}
    </MarkdownMessage>
  )
}

function TurnBar({ item, effort, model }: { item: TextItem; effort?: string; model?: string }) {
  return (
    <div className="turnbar" data-testid="message-turn-actions">
      {model && (
        <span className="turn-effort" data-testid="message-model">
          {model}
        </span>
      )}
      {effort && (
        <span className="turn-effort" data-testid="message-effort">
          {effort}
        </span>
      )}
      <Button
        size="icon-sm"
        variant="ghost"
        tooltip="Copy"
        aria-label="Copy this message"
        onClick={() => void copyTurn(item.text)}
      >
        <CopyIcon size={COPY_ICON_SIZE} className="size-3" />
      </Button>
      <WithTooltip
        content={turnTimeTitle(item.at)}
        trigger={
          <time className="turn-time" dateTime={item.at}>
            {turnTimestampLabel(item.at)}
          </time>
        }
      />
    </div>
  )
}

function TextRowBody({
  chatId,
  item,
  effort,
  model,
  firstReply,
  turnbar,
}: {
  chatId: string
  item: TextItem
  effort?: string
  model?: string
  firstReply: boolean
  turnbar: boolean
}) {
  const [live] = useState(() => !item.settled)
  return (
    <article
      className="row"
      data-row-id={item.id}
      data-role="assistant"
      data-phase={item.phase || undefined}
      data-first-reply={firstReply ? 'true' : undefined}
    >
      <div className={cn('assistant', firstReply && 'frozen')}>
        <MessageBoundary text={item.text}>
          {live ? (
            <LiveText chatId={chatId} item={item} />
          ) : (
            <MarkdownMessageStatic diagrams variant="chat" className="break-words">
              {item.text}
            </MarkdownMessageStatic>
          )}
        </MessageBoundary>
        {item.settled && turnbar && <TurnBar item={item} effort={effort} model={model} />}
      </div>
    </article>
  )
}

export const TextRow = memo(TextRowBody)
