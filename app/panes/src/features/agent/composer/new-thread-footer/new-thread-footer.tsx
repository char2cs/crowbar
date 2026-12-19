import { useRef } from 'react'
import { useStore } from 'zustand'
<<<<<<< HEAD:app/panes/src/features/agent/composer/new-thread-footer.tsx
import { Popover, PopoverContent } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { Skeleton } from '@/components/ui/decoration/skeleton'
import { chatSession } from '@/entries/chat-pane/chat-session'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotUnanswered } from '@/sdk/slot/composer/slot-unanswered'
import { FieldChip } from './new-thread-footer/field-chip'
import { useFooterFeed } from './new-thread-footer/footer-feed'
=======
import { Popover, PopoverContent } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { Skeleton } from '@/components/ui/decoration/skeleton'
import { chatSession } from '@/entries/chat-pane/chat-session'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotUnanswered } from '@/sdk/slot/composer/slot-unanswered'
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/new-thread-footer/new-thread-footer.tsx
import {
  resolvedValue,
  setFooterValue,
  useFooterValues,
  visibleFields,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/fit/use-fitting-count'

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

function ChipOf({ placed, draftId }: { placed: Placed; draftId: string }) {
  const target = useStore(chatSession, (state) => state.draft)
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

function More({ hidden, draftId }: { hidden: Placed[]; draftId: string }) {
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
            draftId={draftId}
          />
        ))}
      </PopoverContent>
    </Popover>
  )
}

function Chips({ chips, draftId }: { chips: Placed[]; draftId: string }) {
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
          <ChipOf placed={placed} draftId={draftId} />
        </div>
      ))}
      {fit < chips.length && <More hidden={chips.slice(fit)} draftId={draftId} />}
    </div>
  )
}

export function NewThreadFooter() {
  const draftId = useStore(chatSession, (state) => state.chatId) ?? ''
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
      <Chips chips={chips} draftId={draftId} />
    </div>
  )
}
