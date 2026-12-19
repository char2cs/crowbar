import { useState } from 'react'
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/trays/plan-tray.tsx
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
=======
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/trays/queue/plan-tray.tsx

const MAX_PIPS = 8
const CARET_PX = 12
const DONE = 'done'
const ACTIVE = 'active'

function PlanPips({ done, total }: { done: number; total: number }) {
  const pips = Math.min(total, MAX_PIPS)
  const lit = Math.round((done / total) * pips)
  return (
    <span className="tray-pips" aria-hidden="true">
      {[...Array(pips).keys()].map((pip) => (
        <i key={pip} data-on={pip < lit || undefined} />
      ))}
    </span>
  )
}

function PlanStep({ step }: { step: PlanItem }) {
  return (
    <li data-status={step.status}>
      {step.status === ACTIVE ? <FlickerSpinner className="size-4" /> : <i className="tray-gap" />}
      <span>{step.text}</span>
    </li>
  )
}

function PlanSteps({ steps }: { steps: PlanItem[] }) {
  const keyed = steps.map((step, i) => ({ step, key: step.id ?? `${i}-${step.text}` }))
  return (
    <ol className="tray-list">
      {keyed.map(({ step, key }) => (
        <PlanStep key={key} step={step} />
      ))}
    </ol>
  )
}

export function PlanTray({ plan }: { plan: PlanItem[] | undefined }) {
  const [open, setOpen] = useState(false)
  const steps = plan ?? []
  const done = steps.filter((step) => step.status === DONE).length
  if (steps.length === 0 || done === steps.length) return null
  const current =
    steps.find((step) => step.status === ACTIVE) ?? steps.find((step) => step.status !== DONE)
  return (
    <section className="tray-section" data-testid="agent-todo-tray">
      <button
        type="button"
        className="tray-head"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      >
        <PlanPips done={done} total={steps.length} />
        <b>
          {done} of {steps.length} done
        </b>
        <span className="tray-current">{open ? '' : current?.text}</span>
        {open ? <CaretUpIcon size={CARET_PX} /> : <CaretDownIcon size={CARET_PX} />}
      </button>
      {open && <PlanSteps steps={steps} />}
    </section>
  )
}
