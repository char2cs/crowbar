import { Button } from '@/components/ui/button/button'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

interface ThreadNoticeProps {
  notice: SlotNotice
  onAction: (notice: SlotNotice) => void
}

export function NoticeRow({ notice, onAction }: ThreadNoticeProps) {
  return (
    <div className="marker-row" data-turn-id={notice.turnId} data-tone={notice.tone}>
      <div className="divider" role="separator" data-testid="agent-event-divider">
        <span className="wavy-rule" />
        <span className="tag" data-testid="agent-thread-notice">
          {notice.text}
        </span>
        <span className="wavy-rule" />
      </div>
      {notice.action && (
        <div className="marker-actions">
          <Button pill size="sm" variant="secondary" onClick={() => onAction(notice)}>
            Retry
          </Button>
        </div>
      )}
    </div>
  )
}
