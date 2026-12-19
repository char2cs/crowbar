import { CaretLeftIcon, CaretRightIcon } from '@phosphor-icons/react'
import type { StepPosition } from '@/features/agent/composer/choice/option/step-position'
import { positioned } from '@/features/agent/composer/handle/positioned'

const CARET_SIZE = 14

function Dots({ index, total }: Pick<StepPosition, 'index' | 'total'>) {
  return (
    <span className="rq-dots" aria-hidden="true">
      {positioned(Array.from({ length: total })).map(({ position }) => (
        <i
          key={position}
          data-on={position === index || undefined}
          data-done={position < index || undefined}
        />
      ))}
    </span>
  )
}

export function ChoiceStepper({ index, total, onPrev, onNext, noun }: StepPosition) {
  return (
    <div className="rq-step" data-testid="agent-choice-position">
      <Dots index={index} total={total} />
      <button type="button" aria-label={`Previous ${noun}`} disabled={index === 0} onClick={onPrev}>
        <CaretLeftIcon size={CARET_SIZE} />
      </button>
      <span className="rq-pos">
        <b>{index + 1}</b> of {total}
      </span>
      <button
        type="button"
        aria-label={`Next ${noun}`}
        disabled={index >= total - 1}
        onClick={onNext}
      >
        <CaretRightIcon size={CARET_SIZE} />
      </button>
    </div>
  )
}
