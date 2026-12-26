import { cva } from 'class-variance-authority'
import {
  CaretDown as ChevronDown,
  CaretUp as ChevronUp,
  MagnifyingGlass as Search,
  X,
} from '@phosphor-icons/react'
import type { ReactNode, RefObject } from 'react'
import { Button } from '@/components/ui/button/button'
import { Input } from '@/components/ui/input/input'
import { cn } from '@/lib/styling/class-names'

interface SearchToggleOption {
  id: string
  label: string
  icon: ReactNode
  active: boolean
  onToggle: VoidFunction
}

type MatchTone = 'default' | 'warning'

const BUTTON = 'button'
const GHOST = 'ghost'

interface SearchPopoverProps {
  value: string
  onChange: (value: string) => void
  onKeyDown?: (event: React.KeyboardEvent<HTMLInputElement>) => void
  onClose: VoidFunction
  placeholder: string
  inputName?: string
  inputRef?: RefObject<HTMLInputElement | null>
  matchLabel?: string | null
  matchTone?: MatchTone
  onNext?: VoidFunction
  onPrevious?: VoidFunction
  canNavigate?: boolean
  options?: SearchToggleOption[]
  leadingControl?: ReactNode
  extraActions?: ReactNode
  secondaryRow?: ReactNode
  className?: string
}

const searchSurfaceVariants = cva(
  'w-[320px] rounded-xl border border-border/70 bg-background/95 p-1.5 shadow-[0_16px_36px_-28px_rgba(0,0,0,0.55)] backdrop-blur-sm',
)

const searchIconButtonVariants = cva(
  'flex size-6 items-center justify-center rounded-lg border border-transparent text-muted-foreground transition-colors hover:border-border/70 hover:bg-muted hover:text-foreground',
  {
    variants: {
      disabled: {
        true: 'cursor-not-allowed opacity-50',
        false: '',
      },
    },
    defaultVariants: {
      disabled: false,
    },
  },
)

const searchToggleButtonVariants = cva(
  'flex size-6 items-center justify-center rounded-lg border border-transparent transition-colors hover:border-border/70 hover:bg-muted',
  {
    variants: {
      active: {
        true: 'border-border/70 bg-muted text-foreground',
        false: 'text-muted-foreground',
      },
    },
    defaultVariants: {
      active: false,
    },
  },
)

function SearchField(
  props: Pick<
    SearchPopoverProps,
    'inputName' | 'inputRef' | 'onChange' | 'onKeyDown' | 'placeholder' | 'value'
  >,
) {
  const { inputName, inputRef, onChange, onKeyDown, placeholder, value } = props

  return (
    <div className="relative min-w-0 flex-1">
      <Search className="-translate-y-1/2 pointer-events-none absolute top-1/2 left-2.5 text-muted-foreground" />
      <Input
        ref={inputRef}
        type="text"
        name={inputName}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={onKeyDown}
        placeholder={placeholder}
        className="ui-text-sm h-8 rounded-lg border-border/80 bg-background py-1 pr-8 pl-8"
      />
      {value && (
        <Button
          type={BUTTON}
          onClick={() => onChange('')}
          variant={GHOST}
          compact
          className="-translate-y-1/2 absolute top-1/2 right-1"
          aria-label="Clear search"
        >
          <X />
        </Button>
      )}
    </div>
  )
}

function MatchLabel({ label, tone }: { label?: string | null; tone: MatchTone }) {
  if (!label) return null

  const toneClass = tone === 'warning' ? 'text-amber-400' : 'text-muted-foreground'

  return <span className={cn('ui-font ui-text-sm shrink-0', toneClass)}>{label}</span>
}

function ToggleOptions({ options }: { options: SearchToggleOption[] }) {
  return (
    <div className="flex items-center gap-1">
      {options.map((option) => (
        <Button
          key={option.id}
          type={BUTTON}
          onClick={option.onToggle}
          variant={GHOST}
          className={searchToggleButtonVariants({ active: option.active })}
          tooltip={option.label}
          aria-label={option.label}
          aria-pressed={option.active}
          compact
        >
          {option.icon}
        </Button>
      ))}
    </div>
  )
}

type MatchNavigationProps = Pick<SearchPopoverProps, 'canNavigate' | 'onNext' | 'onPrevious'>

type NavButtonProps = {
  disabled: boolean
  label: string
  onClick: VoidFunction | undefined
  children: ReactNode
}

function NavButton({ children, disabled, label, onClick }: NavButtonProps) {
  if (!onClick) return null

  return (
    <Button
      type={BUTTON}
      onClick={onClick}
      disabled={disabled}
      variant={GHOST}
      className={searchIconButtonVariants({ disabled })}
      aria-label={label}
      compact
    >
      {children}
    </Button>
  )
}

function MatchNavigation({ canNavigate = true, onNext, onPrevious }: MatchNavigationProps) {
  if (!onPrevious && !onNext) return null

  return (
    <div className="flex items-center gap-1">
      <NavButton disabled={!canNavigate} label="Previous match" onClick={onPrevious}>
        <ChevronUp />
      </NavButton>
      <NavButton disabled={!canNavigate} label="Next match" onClick={onNext}>
        <ChevronDown />
      </NavButton>
    </div>
  )
}

export function SearchPopover(props: SearchPopoverProps) {
  const { className, extraActions, leadingControl, matchLabel, matchTone = 'default' } = props
  const { onClose, options = [], secondaryRow } = props
  const hasControls = options.length > 0 || props.onPrevious || props.onNext

  return (
    <div className={cn(searchSurfaceVariants(), className)}>
      <div className="flex items-center gap-1.5">
        {leadingControl}
        <SearchField {...props} />
        <MatchLabel label={matchLabel} tone={matchTone} />
        {extraActions}
        <Button
          type={BUTTON}
          onClick={onClose}
          variant={GHOST}
          className={searchIconButtonVariants()}
          aria-label="Close search"
          compact
        >
          <X />
        </Button>
      </div>

      {hasControls && (
        <div className="mt-1.5 flex items-center justify-between gap-2">
          <ToggleOptions options={options} />
          <MatchNavigation {...props} />
        </div>
      )}

      {secondaryRow && <div className="mt-1.5">{secondaryRow}</div>}
    </div>
  )
}
