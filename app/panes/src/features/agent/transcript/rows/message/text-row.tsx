import { memo, useLayoutEffect, useRef, useState, type MouseEvent } from 'react'
import { isPhone } from '@/lib/shell/platform'
import { cn } from '@/lib/styling/class-names'
import { Button } from '@/components/ui/button/button'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { useLiveText } from '@/features/agent/hooks/chat/use-chat-feed'
import { turnTimestampLabel, turnTimeTitle } from '@/features/agent/lib/turn-time'
import { CopyIcon } from '@/features/agent/agent-icons'
import { fuller } from '@/features/agent/stores/fold/fold-live'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import { joinTables } from '@/features/agent/transcript/lib/layout/tables-in-step'
import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { MessageBoundary } from '@/features/agent/transcript/rows/message-boundary'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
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
      {item.fullSeq === undefined && (
        <Button
          size="icon-sm"
          variant="ghost"
          tooltip="Copy"
          aria-label="Copy this message"
          onClick={() => void copyTurn(item.text)}
        >
          <CopyIcon size={COPY_ICON_SIZE} className="size-3" />
        </Button>
      )}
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

function useJoinedTables(seam: MessagePart['seam']) {
  const row = useRef<HTMLElement>(null)
  useLayoutEffect(() => {
    if (seam && row.current) joinTables(row.current)
  }, [seam])
  return row
}

const OWN_TAPS = 'a, button, summary, img, input, [role="button"]'

function isPlainTap({ target }: MouseEvent): boolean {
  const isTaken = target instanceof Element && target.closest(OWN_TAPS) !== null
  return !isTaken && document.getSelection()?.isCollapsed !== false
}

function useTapForActions() {
  const touch = isPhone()
  const [isTapped, setTapped] = useState(false)
  const onTap = (event: MouseEvent) => {
    if (isPlainTap(event)) setTapped((was) => !was)
  }
  return { areActionsShown: !touch || isTapped, onTap: touch ? onTap : undefined }
}

function TextRowBody({
  chatId,
  item,
  effort,
  model,
  firstReply,
  turnbar,
  part,
}: {
  chatId: string
  item: TextItem
  effort?: string
  model?: string
  firstReply: boolean
  turnbar: boolean
  part?: MessagePart
}) {
  const [live] = useState(() => !item.settled)
  const { areActionsShown, onTap } = useTapForActions()
  const text = part?.text ?? item.text
  const row = useJoinedTables(part?.seam)
  const hasActions = item.settled && turnbar
  return (
    <article
      ref={row}
      className="row"
      data-row-id={part?.id ?? item.id}
      data-role="assistant"
      data-phase={item.phase || undefined}
      data-seam={part?.seam}
      data-long={part || item.fullSeq !== undefined ? 'true' : undefined}
      data-first-reply={firstReply ? 'true' : undefined}
    >
      <div
        role="presentation"
        className={cn('assistant', firstReply && 'frozen')}
        onClick={hasActions ? onTap : undefined}
      >
        <MessageBoundary text={text}>
          {live && !part ? (
            <LiveText chatId={chatId} item={item} />
          ) : (
            <MarkdownMessageStatic diagrams variant="chat" className="break-words">
              {text}
            </MarkdownMessageStatic>
          )}
        </MessageBoundary>
        {(!part || part.last) && (
          <ShowFull chatId={chatId} id={item.id} fullSeq={item.fullSeq} what="message" />
        )}
        {hasActions && areActionsShown && <TurnBar item={item} effort={effort} model={model} />}
      </div>
    </article>
  )
}

export const TextRow = memo(TextRowBody)
