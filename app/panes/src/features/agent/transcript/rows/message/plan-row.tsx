import { memo, useState } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import type { PlanSnapshotItem } from '@/features/agent/stores/item/dialogue/plan-snapshot-item'

const CARET_SIZE = 12

function PlanSteps({ steps }: { steps: PlanSnapshotItem['items'] }) {
  const keyed = steps.map((step, i) => ({ key: step.id ?? `${i}-${step.text}`, step }))
  return (
    <ol className="plan" data-selectable>
      {keyed.map(({ key, step }) => (
        <li key={key} data-status={step.status}>
          {step.text}
        </li>
      ))}
    </ol>
  )
}

function PlanRowBody({ item }: { item: PlanSnapshotItem }) {
  const [open, setOpen] = useState(false)
  const done = item.items.filter((step) => step.status === 'done').length
  return (
    <article className="row plan-row" data-row-id={item.id}>
      <div className="assistant">
        <button
          type="button"
          className="reasoning-toggle"
          aria-expanded={open}
          onClick={() => setOpen((o) => !o)}
        >
          Tasks · {done}/{item.items.length} done
          <CaretRightIcon size={CARET_SIZE} />
        </button>
        {open && <PlanSteps steps={item.items} />}
      </div>
    </article>
  )
}

export const PlanRow = memo(PlanRowBody)
