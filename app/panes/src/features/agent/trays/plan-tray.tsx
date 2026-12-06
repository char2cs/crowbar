import { useState } from 'react'
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import type { PlanItem } from '@/features/agent/api/chat-rows'

const MAX_PIPS = 8
const CARET_PX = 12

export function PlanTray({ plan }: { plan: PlanItem[] | undefined }) {
  const [open, setOpen] = useState(false)
  const steps = plan ?? []
  const done = steps.filter((step) => step.status === 'done').length
  if (steps.length === 0 || done === steps.length) return null
  const pips = Math.min(steps.length, MAX_PIPS)
  const current =
    steps.find((step) => step.status === 'active') ?? steps.find((step) => step.status !== 'done')
  return (
    <section className="tray-section" data-testid="agent-todo-tray">
      <button
        type="button"
        className="tray-head"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      >
        <span className="tray-pips" aria-hidden="true">
          {[...Array(pips).keys()].map((pip) => (
            <i key={pip} data-on={pip < Math.round((done / steps.length) * pips) || undefined} />
          ))}
        </span>
        <b>
          {done} of {steps.length} done
        </b>
        <span className="tray-current">{open ? '' : current?.text}</span>
        {open ? <CaretUpIcon size={CARET_PX} /> : <CaretDownIcon size={CARET_PX} />}
      </button>
      {open && (
        <ol className="tray-list">
          {steps.map((step, i) => (
            // react-doctor-disable-next-line no-array-index-as-key -- a replaced plan's steps carry no id; the text is part of the key
            <li key={step.id ?? `${i}-${step.text}`} data-status={step.status}>
              {step.status === 'active' ? (
                <FlickerSpinner className="size-4" />
              ) : (
                <i className="tray-gap" />
              )}
              <span>{step.text}</span>
            </li>
          ))}
        </ol>
      )}
    </section>
  )
}
