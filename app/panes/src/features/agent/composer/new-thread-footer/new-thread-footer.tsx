import { useLayoutEffect, useRef, useState } from 'react'
import { useStore } from 'zustand'
import { Popover, PopoverContent } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { Skeleton } from '@/components/ui/decoration/skeleton'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotUnanswered } from '@/sdk/slot/slot-unanswered'
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  claimAutoOpen,
  resolvedValue,
  setFooterValue,
  useAutoOpened,
  useFooterValues,
  visibleFields,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/use-fitting-count'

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
      claimOpen={opens ? () => claimAutoOpen(draftId) : undefined}
    />
  )
}

type DraftIds = Omit<FooterDraft, 'visible'>

function More({ hidden, opens, ...draft }: DraftIds & { hidden: Placed[]; opens?: string }) {
  const [startsOpen] = useState(
    () =>
      !useAutoOpened.getState()[draft.draftId] && hidden.some((placed) => keyOf(placed) === opens),
  )
  return (
    <Popover defaultOpen={startsOpen}>
      <PopoverTrigger
        data-footer-more
        className="chip inline-flex items-center"
        aria-label={`${hidden.length} more`}
      >
        +{hidden.length}
      </PopoverTrigger>
      <PopoverContent side="top" align="end">
        <div className="flex flex-col items-start gap-2 whitespace-nowrap">
          {hidden.map((placed) => (
            <ChipOf
              key={keyOf(placed)}
              placed={placed}
              opens={keyOf(placed) === opens}
              {...draft}
            />
          ))}
        </div>
      </PopoverContent>
    </Popover>
  )
}

function useMounted(): boolean {
  const [mounted, setMounted] = useState(false)
  useLayoutEffect(() => setMounted(true), [])
  return mounted
}

function Chips({ chips, visible, ...draft }: FooterDraft & { chips: Placed[] }) {
  const row = useRef<HTMLDivElement>(null)
  const fit = useFittingCount(row, chips.map(keyOf))
  const measured = useMounted()
  const waiting = useWaitingList({ ...draft, visible }, chips)
  const opens = measured ? waiting : undefined
  return (
    <div ref={row} className="relative flex min-w-0 flex-1 items-center gap-1 overflow-hidden">
      {chips.map((placed, at) => (
        <div
          key={keyOf(placed)}
          data-footer-chip
          aria-hidden={at >= fit || undefined}
          inert={at >= fit}
          className={at >= fit ? 'pointer-events-none invisible absolute' : undefined}
        >
          <ChipOf placed={placed} opens={at < fit && keyOf(placed) === opens} {...draft} />
        </div>
      ))}
      {fit < chips.length && <More hidden={chips.slice(fit)} opens={opens} {...draft} />}
    </div>
  )
}

export function NewThreadFooter({ paneId, draftId, visible }: FooterDraft) {
  const state = useFooterFeed((feed) => feed.state)
  const retry = useFooterFeed((feed) => feed.retry)
  const chips = useChips(draftId)
  return (
    <div className="flex min-w-0 flex-1 items-center gap-1" data-testid="new-thread-footer">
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
