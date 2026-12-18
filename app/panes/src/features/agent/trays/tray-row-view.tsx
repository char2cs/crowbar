import { XIcon } from '@phosphor-icons/react'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { formatClock, useTextClock } from '@/features/agent/activity/lib/text-clock'
import type { TrayRow } from '@/features/agent/trays/lib/tray-row'

const MS_PER_SECOND = 1000
const STOP_ICON_PX = 12

function ranSeconds({ startedAt, endedAt }: TrayRow): number {
  const span = endedAt ? Date.parse(endedAt) - Date.parse(startedAt) : Number.NaN
  return Number.isNaN(span) ? 0 : Math.round(span / MS_PER_SECOND)
}

function StopButton({ noun, onStop }: { noun: string; onStop: () => void }) {
  const label = `End this ${noun}`
  return (
    <WithTooltip
      content={label}
      trigger={
        <button type="button" className="tray-stop" aria-label={label} onClick={onStop}>
          <XIcon size={STOP_ICON_PX} />
        </button>
      }
    />
  )
}

export function TrayRowView({ row, onStop }: { row: TrayRow; onStop?: (shellId: string) => void }) {
  const running = row.status === 'running'
  const noun = row.kind === 'monitor' ? 'monitor' : 'shell'
  const { shellId } = row
  const stop = running && !row.stopping && shellId && onStop ? () => onStop(shellId) : undefined
  const ranFor = ranSeconds(row)
  const clockRef = useTextClock(row.startedAt, formatClock)
  const lines = (
    <span className="tray-lines">
      <i className="tray-who">{row.label}</i>
      <i className="tray-what">{row.detail}</i>
    </span>
  )
  return (
    <li data-kind={row.kind} data-status={row.status}>
      {running ? <FlickerSpinner className="size-4" /> : <i className="tray-gap" />}
      {row.hint ? <WithTooltip trigger={lines} content={row.hint} /> : lines}
      {!running && ranFor > 0 && <i className="tray-clock">{formatClock(ranFor)}</i>}
      {running && <i className="tray-clock" data-testid="agent-tray-clock" ref={clockRef} />}
      {stop && <StopButton noun={noun} onStop={stop} />}
    </li>
  )
}
