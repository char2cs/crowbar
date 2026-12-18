import { Asterisk, CaretDown, CaretUp, TextAa, X } from '@phosphor-icons/react'
import { Button } from '@/review/control/basic/button'
import type { SearchStep } from '@/review/search/model/search-step'

const GHOST = 'ghost'

interface StepButtonsProps {
  hasHits: boolean
  onMove(step: SearchStep): void
}

interface ToggleButtonsProps {
  caseSensitive: boolean
  regex: boolean
  onToggleCase(): void
  onToggleRegex(): void
}

interface SearchToolbarProps extends StepButtonsProps, ToggleButtonsProps {
  position: string
  onClose?(): void
}

function StepButtons({ hasHits, onMove }: StepButtonsProps) {
  return (
    <>
      <Button
        size="xs"
        variant={GHOST}
        disabled={!hasHits}
        onClick={() => onMove(-1)}
        aria-label="Previous match"
        tooltip="Previous match (Shift+Enter)"
      >
        <CaretUp />
      </Button>
      <Button
        size="xs"
        variant={GHOST}
        disabled={!hasHits}
        onClick={() => onMove(1)}
        aria-label="Next match"
        tooltip="Next match (Enter)"
      >
        <CaretDown />
      </Button>
    </>
  )
}

function ToggleButtons(props: ToggleButtonsProps) {
  const { caseSensitive, regex } = props
  return (
    <>
      <Button
        size="xs"
        variant={caseSensitive ? 'secondary' : GHOST}
        aria-pressed={caseSensitive}
        onClick={props.onToggleCase}
        aria-label="Match case"
        tooltip="Match case"
      >
        <TextAa />
      </Button>
      <Button
        size="xs"
        variant={regex ? 'secondary' : GHOST}
        aria-pressed={regex}
        onClick={props.onToggleRegex}
        aria-label="Use regular expression"
        tooltip="Use regular expression"
      >
        <Asterisk />
      </Button>
    </>
  )
}

export function SearchToolbar({ position, onClose, ...rest }: SearchToolbarProps) {
  return (
    <>
      <span className="rv-search-position">{position}</span>
      <StepButtons hasHits={rest.hasHits} onMove={rest.onMove} />
      <ToggleButtons
        caseSensitive={rest.caseSensitive}
        regex={rest.regex}
        onToggleCase={rest.onToggleCase}
        onToggleRegex={rest.onToggleRegex}
      />
      {onClose && (
        <Button
          size="xs"
          variant={GHOST}
          onClick={onClose}
          aria-label="Close search"
          tooltip="Close (Esc)"
        >
          <X />
        </Button>
      )}
    </>
  )
}
