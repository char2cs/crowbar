import { memo, useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/rows/marker-row.tsx
import { Button } from '@/components/ui/button/button'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { MarkerItem } from '@/features/agent/stores/item/kind/marker-item'
import type { NoticeActions } from '@/features/agent/transcript/lib/notice/notice-actions'
import { markerPill } from '@/features/agent/transcript/rows/notice/marker-pill'
import { noticeAction, noticeWords } from '@/features/agent/transcript/rows/notice/marker-notice-words'
import { MoveMarker } from '@/features/agent/transcript/rows/notice/move-marker'
=======
import { Button } from '@/components/ui/button/button'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { MarkerItem } from '@/features/agent/stores/item/kind/marker-item'
import type { NoticeActions } from '@/features/agent/transcript/lib/notice/notice-actions'
import { markerPill } from '@/features/agent/transcript/rows/notice/marker-pill'
import { noticeAction, noticeWords } from '@/features/agent/transcript/rows/notice/marker-notice-words'
import { MoveMarker } from '@/features/agent/transcript/rows/notice/move-marker'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/rows/notice/marker-row.tsx

interface NoticeProps {
  item: MarkerItem
  text: string
  rest?: string
  actions: NoticeActions
}

interface MarkerProps {
  chatId: string
  item: MarkerItem
  providers: AgentProvider[]
  actions: NoticeActions
  provider?: string
}

function NoticeText({ text, rest }: { text: string; rest?: string }) {
  return (
    <div className="tx" data-selectable>
      <b>{text || 'The agent warned of a problem'}</b>
      {rest && (
        <>
          {' '}
          <span className="s">{rest}</span>
        </>
      )}
    </div>
  )
}

function NoticeButton({ label, ...rest }: { label: string } & React.ComponentProps<typeof Button>) {
  return (
    <Button pill size="sm" variant="outline" className="notice-action" {...rest}>
      {label}
    </Button>
  )
}

function NoticeRecords({ records }: { records: string[] }) {
  return (
    <ul className="marker-notice-records" data-testid="agent-marker-records" data-selectable>
      {records.map((record) => (
        <li key={record}>{record}</li>
      ))}
    </ul>
  )
}

function NoticeRow({ item, text, rest, actions }: NoticeProps) {
  const [shown, setShown] = useState(false)
  const records = item.marker === 'legacy_unreadable' ? item.records : undefined
  const action = noticeAction(item, actions)
  const listed = !!records && records.length > 0
  return (
    <article className="row" data-row-id={item.id} data-role="notice">
      <div className="marker-notice" role="status" data-testid="agent-marker-notice">
        <NoticeText text={text} rest={rest} />
        {action && <NoticeButton label={action.label} onClick={action.onClick} />}
        {listed && (
          <NoticeButton
            label={shown ? 'Hide them' : 'Show them'}
            aria-expanded={shown}
            onClick={() => setShown((was) => !was)}
          />
        )}
        {shown && records && <NoticeRecords records={records} />}
      </div>
    </article>
  )
}

function MarkerRowBody({ chatId, item, providers, actions, provider }: MarkerProps) {
  if (item.move?.prepare) return null
  const words = noticeWords(item)
  if (words) return <NoticeRow item={item} actions={actions} {...words} />
  const { label, testId } = markerPill(item, providers, provider)
  return (
    <div className="marker-row" data-row-id={item.id}>
      <div className="divider" role="separator" data-testid="agent-event-divider">
        <span className="wavy-rule" />
        <span className="tag" data-testid={testId}>
          {item.command && (
            <span className="slash-marker" data-testid="slash-command">
              {item.command}
            </span>
          )}
          <span className={item.command ? 'tag-result' : undefined}>{label}</span>
        </span>
        <span className="wavy-rule" />
      </div>
      {item.move && <MoveMarker chatId={chatId} move={item.move} />}
    </div>
  )
}

export const MarkerRow = memo(MarkerRowBody)
