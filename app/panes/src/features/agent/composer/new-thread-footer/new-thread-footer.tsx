import { useRef } from 'react'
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
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  resolvedValue,
  setFooterValue,
  useFooterValues,
  visibleFields,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/use-fitting-count'

interface FooterDraft {
  paneId: string
  draftId: string
}

interface Placed {
  footer: SlotFooter
  field: SlotField
}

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

function ChipOf({ placed, paneId, draftId }: FooterDraft & { placed: Placed }) {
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
    />
  )
}

function More({ hidden, ...draft }: FooterDraft & { hidden: Placed[] }) {
  return (
    <Popover>
      <PopoverTrigger
        data-footer-more
        className="chip inline-flex items-center"
        aria-label={`${hidden.length} more`}
      >
        +{hidden.length}
      </PopoverTrigger>
      <PopoverContent side="top" align="end" className="flex flex-col gap-1 p-2">
        {hidden.map((placed) => (
          <ChipOf
            key={`${placed.footer.extensionId}/${placed.field.id}`}
            placed={placed}
            {...draft}
          />
        ))}
      </PopoverContent>
    </Popover>
  )
}

function Chips({ chips, ...draft }: FooterDraft & { chips: Placed[] }) {
  const row = useRef<HTMLDivElement>(null)
  const fit = useFittingCount(row, chips.length)
  return (
    <div ref={row} className="relative flex min-w-0 flex-1 items-center gap-1 overflow-hidden">
      {chips.map((placed, at) => (
        <div
          key={`${placed.footer.extensionId}/${placed.field.id}`}
          data-footer-chip
          aria-hidden={at >= fit || undefined}
          inert={at >= fit}
          className={at >= fit ? 'pointer-events-none invisible absolute' : undefined}
        >
          <ChipOf placed={placed} {...draft} />
        </div>
      ))}
      {fit < chips.length && <More hidden={chips.slice(fit)} {...draft} />}
    </div>
  )
}

export function NewThreadFooter({ paneId, draftId }: FooterDraft) {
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
      <Chips chips={chips} paneId={paneId} draftId={draftId} />
    </div>
  )
}
