import { useStore } from 'zustand'
import { Skeleton } from '@/components/ui/decoration/skeleton'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotUnanswered } from '@/sdk/slot/slot-unanswered'
import { claimOpenOf } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  resolvedValue,
  setFooterValue,
  useFooterValues,
  visibleFields,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'

interface FooterDraft {
  paneId: string
  draftId: string
  visible: boolean
}

type ChipProps = Omit<FooterDraft, 'visible'> & { placed: Placed; opens: boolean }

interface Placed {
  footer: SlotFooter
  field: SlotField
}

const IMPORT_MODE = 'import'

const keyOf = ({ footer, field }: Placed) => `${footer.extensionId}/${field.id}`

function Unanswered({ name, onRetry }: { name: SlotUnanswered['name']; onRetry: () => void }) {
  return (
    <span role="status" className="inline-flex items-center gap-1">
      <span className="text-muted-foreground">{name} didn’t answer</span>
      <button type="button" className="chip" onClick={onRetry}>
        Retry
      </button>
    </span>
  )
}

function useChips(draftId: string): Placed[] {
  const footers = useFooterFeed((state) => state.footers)
  const held = useFooterValues((state) => state[draftId])
  return footers.flatMap((footer) =>
    visibleFields(footer.fields, held?.[footer.extensionId]).map((field) => ({ footer, field })),
  )
}

function asksFirst({ field }: Placed): boolean {
  const { kind } = field
  if (kind.kind !== 'select' && kind.kind !== 'multiselect') return false
  return field.required && kind.value.kind === 'fromAction'
}

function nothingIn(value: FieldValue): boolean {
  return value === '' || (Array.isArray(value) && value.length === 0)
}

function useWaitingList({ paneId, draftId, visible }: FooterDraft, chips: Placed[]) {
  const mode = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft?.mode)
  const held = useFooterValues((state) => state[draftId])
  if (mode !== IMPORT_MODE || !visible) return undefined
  const waiting = chips.find((placed) => {
    const chosen = held?.[placed.footer.extensionId]?.[placed.field.id]
    return asksFirst(placed) && nothingIn(resolvedValue(placed.field, chosen))
  })
  return waiting && keyOf(waiting)
}

function ChipOf({ placed, paneId, draftId, opens }: ChipProps) {
  const target = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft ?? NO_DRAFT)
  const { footer, field } = placed
  const held = useFooterValues((state) => state[draftId]?.[footer.extensionId]?.[field.id])
  return (
    <FieldChip
      extensionId={footer.extensionId}
      field={field}
      value={resolvedValue(field, held)}
      target={target}
      onChange={(value) => setFooterValue(draftId, footer.extensionId, field.id, value)}
      claimOpen={opens ? claimOpenOf(draftId) : undefined}
    />
  )
}

function Chips({ chips, visible, ...draft }: FooterDraft & { chips: Placed[] }) {
  const opens = useWaitingList({ ...draft, visible }, chips)
  return chips.map((placed) => (
    <div key={keyOf(placed)} className="flex min-w-0 max-w-full">
      <ChipOf placed={placed} opens={keyOf(placed) === opens} {...draft} />
    </div>
  ))
}

export function NewThreadFooter({ paneId, draftId, visible }: FooterDraft) {
  const state = useFooterFeed((feed) => feed.state)
  const retry = useFooterFeed((feed) => feed.retry)
  const chips = useChips(draftId)
  return (
    <div className="contents" data-testid="new-thread-footer">
      {state.waiting.map((id) => (
        <Skeleton key={id} className="h-7 w-20 rounded-full" aria-label="Loading options" />
      ))}
      {state.didNotAnswer.map((missing) => (
        <Unanswered key={missing.extensionId} name={missing.name} onRetry={retry} />
      ))}
      <Chips chips={chips} paneId={paneId} draftId={draftId} visible={visible} />
    </div>
  )
}
