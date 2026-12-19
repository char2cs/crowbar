import { memo, useCallback } from 'react'
import {
  CaretRightIcon,
  CheckIcon,
  CircleDashedIcon,
  ProhibitIcon,
  StopIcon,
  XIcon,
} from '@phosphor-icons/react'
import type { Icon } from '@phosphor-icons/react'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { TurnDiffPreview } from '@/features/agent/activity/turn-diff-preview'
import { useLiveText } from '@/features/agent/hooks/chat/use-chat-feed'
import { describeResolvedChoice } from '@/features/agent/composer/choice/ask/ask-labels'
import { toggleRow, useRowOpen } from '@/features/agent/stores/chat-store'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { FAMILY_ICONS, OTHER_ICON } from '@/features/agent/transcript/lib/tool/family-icons'
import {
  diffStat,
  formatDuration,
  labelText,
  toolLabel,
} from '@/features/agent/transcript/lib/tool/tool-label'
import { McpServerBadge } from '@/features/agent/transcript/rows/work/mcp-server-badge'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
import { ToolPayload } from '@/features/agent/transcript/rows/work/tool-payload'
import { plain } from '@/features/agent/transcript/lib/payload/payload-text'

const GLYPH_SIZE = 12
const RUNNING = 'running'
const DENIED = 'denied'
const STOPPED = 'stopped'
const UNAVAILABLE = 'unavailable'

interface Outcome {
  kind: 'failed' | typeof DENIED | typeof STOPPED | typeof UNAVAILABLE | 'awaiting'
  text: string
  Glyph: Icon
}

const OUTCOMES: Partial<Record<ToolItem['status'], Outcome>> = {
  error: { kind: 'failed', text: 'Failed', Glyph: XIcon },
  declined: { kind: DENIED, text: 'Denied', Glyph: ProhibitIcon },
  interrupted: { kind: STOPPED, text: 'Stopped', Glyph: StopIcon },
  abandoned: { kind: UNAVAILABLE, text: 'Result unavailable', Glyph: CircleDashedIcon },
}

function noteKind(note: string): string {
  if (note.startsWith('Denied')) return DENIED
  if (note === 'Timed out' || note === 'Not answered') return UNAVAILABLE
  return 'allowed'
}

const AWAITING: Outcome = {
  kind: 'awaiting',
  text: 'Needs your answer',
  Glyph: CircleDashedIcon,
}

function StatusGlyph({ status, outcome }: { status: ToolItem['status']; outcome?: Outcome }) {
  if (outcome) {
    const { Glyph } = outcome
    return (
      <Glyph
        size={GLYPH_SIZE}
        weight={outcome.kind === STOPPED ? 'fill' : 'regular'}
        className="tool-glyph"
      />
    )
  }
  if (status === RUNNING) return <FlickerSpinner className="size-3" />
  return status === 'ok' ? <CheckIcon size={GLYPH_SIZE} className="tool-glyph" /> : null
}

function Label({ item, waiting }: { item: ToolItem; waiting: boolean }) {
  const { verb, subject } = toolLabel(waiting ? { ...item, status: RUNNING } : item)
  const live = item.status === RUNNING && !waiting ? '' : undefined
  if (item.family === 'mcp') {
    return (
      <span className="tool-call-label" data-testid="agent-tool-label">
        <McpServerBadge server={verb} />
        <span className="tool-call-verb" data-live={live}>
          {' · '}
          {subject?.display}
        </span>
      </span>
    )
  }
  return (
    <span className="tool-call-label" data-testid="agent-tool-label">
      <span className="tool-call-verb" data-live={live}>
        {verb}
      </span>
      {subject && <span className="tool-call-subject">{subject.display}</span>}
    </span>
  )
}

function ToolState({ item, outcome }: { item: ToolItem; outcome?: Outcome }) {
  if (item.askNote) {
    return (
      <span
        className="tool-call-note"
        data-outcome={noteKind(item.askNote)}
        data-testid="agent-tool-ask-note"
      >
        {item.askNote}
      </span>
    )
  }
  if (!outcome) return null
  return (
    <span className="tool-call-state" data-outcome={outcome.kind}>
      {outcome.text}
    </span>
  )
}

function toolSummary(item: ToolItem, outcome: Outcome | undefined) {
  const Icon = FAMILY_ICONS[item.family] ?? OTHER_ICON
  return (
    <span className="tool-call-summary">
      <StatusGlyph status={item.status} outcome={outcome} />
      <span className="kind" data-tool-kind={item.body.kind}>
        <Icon size={GLYPH_SIZE} />
      </span>
      <Label item={item} waiting={item.askId !== undefined} />
      <ToolState item={item} outcome={outcome} />
    </span>
  )
}

function costLabel(item: ToolItem, patch: string): string {
  const stat = patch && item.fullSeq === undefined ? diffStat(patch) : null
  const { durationMs } = item.body
  return [
    stat && `+${stat.added} −${stat.removed}`,
    durationMs !== undefined && formatDuration(durationMs),
  ]
    .filter(Boolean)
    .join(' · ')
}

function ToolDetails({ chatId, item, patch }: { chatId: string; item: ToolItem; patch: string }) {
  const { body } = item
  const showFull = (what: string) => (
    <ShowFull chatId={chatId} id={item.id} fullSeq={item.fullSeq} what={what} />
  )
  return (
    <>
      {patch && (
        <div className="turn-diff tool-turn-diff" data-testid="agent-tool-diff">
          <TurnDiffPreview diff={patch} turnId={item.toolId} target={body.target} />
        </div>
      )}
      {patch && showFull('diff')}
      {(body.output || body.error) && (
        <pre className="tool-call-output" data-testid="agent-tool-short-output" data-selectable>
          {plain(body.output || body.error || '')}
        </pre>
      )}
      {!patch && body.output && showFull('output')}
      {(body.inputRef || body.resultRef) && (
        <ToolPayload chatId={chatId} inputRef={body.inputRef} resultRef={body.resultRef} />
      )}
    </>
  )
}

function ToolToggle({ open, onToggle }: { open: boolean; onToggle: () => void }) {
  return (
    <button
      type="button"
      className="tool-row-toggle"
      aria-label="Show tool details"
      aria-expanded={open}
      onClick={onToggle}
    >
      <CaretRightIcon size={GLYPH_SIZE} />
    </button>
  )
}

function ToolRowBody({ chatId, item }: { chatId: string; item: ToolItem }) {
  const open = useRowOpen(chatId, item.id)
  const { body, status, family } = item
  const liveDiff = useLiveText(chatId, item.toolId, 'diff')
  const patch = family === 'edit' ? body.diff || liveDiff || '' : ''
  const expandable = Boolean(body.inputRef || body.resultRef || body.output || body.error || patch)
  const awaiting = item.askId !== undefined
  const outcome = awaiting ? AWAITING : OUTCOMES[status]
  const cost = costLabel(item, patch)
  const reveal = useCallback(
    (el: HTMLLIElement | null) => {
      if (awaiting) el?.scrollIntoView?.({ block: 'nearest' })
    },
    [awaiting],
  )
  const summary = toolSummary(item, outcome)
  return (
    <article
      className="row activity-tool-row"
      data-row-id={item.id}
      data-testid="agent-activity-tool"
      data-tool-id={item.toolId}
      data-family={family}
      aria-label={labelText(item)}
    >
      <div className="assistant">
        <ul className="tools">
          <li data-status={awaiting ? 'awaiting_approval' : status} ref={reveal}>
            <div className="tool-row">
              {cost ? <WithTooltip trigger={summary} content={cost} /> : summary}
              {expandable && <ToolToggle open={open} onToggle={() => toggleRow(chatId, item.id)} />}
            </div>
            {open && <ToolDetails chatId={chatId} item={item} patch={patch} />}
          </li>
        </ul>
      </div>
    </article>
  )
}

export const ToolRow = memo(ToolRowBody)

function AskRowBody({ item }: { item: AskItem }) {
  if (item.choice.pending) return null
  return (
    <article className="row" data-row-id={item.id}>
      <div className="assistant">
        <ul className="tools" data-testid="agent-turn-choices">
          <li data-resolution={item.choice.resolution}>
            <span>{describeResolvedChoice(item.choice)}</span>
          </li>
        </ul>
      </div>
    </article>
  )
}

export const AskRow = memo(AskRowBody)
