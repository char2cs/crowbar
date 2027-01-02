import { useEffectEvent, useLayoutEffect, useRef, useState } from 'react'
import { useStore } from 'zustand'
import { Skeleton } from '@/components/ui/decoration/skeleton'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SlotUnanswered } from '@/sdk/slot/slot-unanswered'
import { claimOpenOf } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { ChoiceEnd } from '@/features/agent/composer/new-thread-footer/choice-end'
import {
  handKeyboard,
  keyOf,
  nothingIn,
} from '@/features/agent/composer/new-thread-footer/hand-keyboard'
import type { Placed } from '@/features/agent/composer/new-thread-footer/placed'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  resolvedValue,
  setFooterValue,
  useHasAutoOpened,
  useHeldFooterValues,
  visibleFields,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'

interface FooterDraft {
  paneId: string
  draftId: string
  visible: boolean
}

type ChipProps = Omit<FooterDraft, 'visible'> & {
  placed: Placed
  opens: boolean
  onDone: (value: FieldValue, end: ChoiceEnd) => void
}

const IMPORT_MODE = 'import'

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
  const held = useHeldFooterValues(draftId)
  return footers.flatMap((footer) =>
    visibleFields(footer.fields, held?.[footer.extensionId]).map((field) => ({ footer, field })),
  )
}

function asksFirst({ field }: Placed): boolean {
  const { kind } = field
  if (kind.kind !== 'select' && kind.kind !== 'multiselect') return false
  return field.required && kind.value.kind === 'fromAction'
}

function useWaitingList({ paneId, draftId, visible }: FooterDraft, chips: Placed[]) {
  const mode = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft?.mode)
  const held = useHeldFooterValues(draftId)
  const opened = useHasAutoOpened(draftId)
  const asksNow = visible && !opened
  if (mode !== IMPORT_MODE || !asksNow) return undefined
  const waiting = chips.find((placed) => {
    const chosen = held?.[placed.footer.extensionId]?.[placed.field.id]
    return asksFirst(placed) && nothingIn(resolvedValue(placed.field, chosen))
  })
  return waiting && keyOf(waiting)
}

function ChipOf({ placed, paneId, draftId, opens, onDone }: ChipProps) {
  const target = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft ?? NO_DRAFT)
  const { footer, field } = placed
  const held = useHeldFooterValues(draftId)?.[footer.extensionId]?.[field.id]
  return (
    <FieldChip
      extensionId={footer.extensionId}
      field={field}
      value={resolvedValue(field, held)}
      target={target}
      onChange={(value) => setFooterValue(draftId, footer.extensionId, field.id, value)}
      claimOpen={opens ? claimOpenOf(draftId) : undefined}
      onDone={onDone}
    />
  )
}

type Choice = { placed: Placed; value: FieldValue; end: ChoiceEnd }

type ChipsProps = FooterDraft & { chips: Placed[]; onSettled: () => void }

function useKeyboardAfterChoice(draftId: string, onSettled: () => void) {
  const root = useRef<HTMLDivElement>(null)
  const [made, setMade] = useState<Choice>()
  const settle = useEffectEvent((choice: NonNullable<typeof made>) =>
    handKeyboard({ draftId, root: root.current, onSettled, ...choice }),
  )
  useLayoutEffect(() => {
    if (made) settle(made)
  }, [made])
  return { root, choose: setMade }
}

function Chips({ chips, visible, onSettled, ...draft }: ChipsProps) {
  const opens = useWaitingList({ ...draft, visible }, chips)
  const { root, choose } = useKeyboardAfterChoice(draft.draftId, onSettled)
  return (
    <div ref={root} className="contents">
      {chips.map((placed) => (
        <div
          key={keyOf(placed)}
          data-footer-field={keyOf(placed)}
          className="flex min-w-0 max-w-full"
        >
          <ChipOf
            placed={placed}
            opens={keyOf(placed) === opens}
            onDone={(value, end) => choose({ placed, value, end })}
            {...draft}
          />
        </div>
      ))}
    </div>
  )
}

export function NewThreadFooter({
  paneId,
  draftId,
  visible,
  onSettled,
}: FooterDraft & { onSettled: () => void }) {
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
      <Chips
        chips={chips}
        paneId={paneId}
        draftId={draftId}
        visible={visible}
        onSettled={onSettled}
      />
    </div>
  )
}
