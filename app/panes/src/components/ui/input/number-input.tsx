import type React from 'react'
import { Minus, Plus } from '@phosphor-icons/react'
import { useCallback, useEffect, useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

const MIN_STEP_PRECISION = 6
const BLANK_ENTRIES = ['', '-']
const STEP_KEYS: Record<string, 1 | -1 | undefined> = { ArrowUp: 1, ArrowDown: -1 }

const iconSizes = { xs: 'size-3', sm: 'size-3.5', md: 'size-4' } as const
const fieldHeights = { xs: 'h-6', sm: 'h-7', md: 'h-8' } as const

type OverriddenKeys = 'size' | 'onChange'

interface InputProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, OverriddenKeys> {
  size?: 'xs' | 'sm' | 'md'
  onChange?: (value: number) => void
}

const numberInputFieldPadding = {
  xs: 'px-2',
  sm: 'px-2',
  md: 'px-3',
} as const

const numberInputTextSize = {
  xs: 'ui-text-sm',
  sm: 'ui-text-sm',
  md: 'ui-text-base',
} as const

const parseNumber = (raw: string | number | readonly string[]) => {
  const normalized = Array.isArray(raw) ? raw[0] : raw
  return Number.parseFloat(normalized.toString())
}

type NumberLimits = { max: number; min: number; precision: number; step: number }

function numberLimits(props: InputProps): NumberLimits {
  const step = props.step ? parseNumber(props.step) : 1
  const isUsableStep = Number.isFinite(step) && step > 0
  const precision = isUsableStep ? (step.toString().split('.')[1]?.length ?? 0) : 0
  const min = props.min ? parseNumber(props.min) : Number.MIN_SAFE_INTEGER
  const max = props.max ? parseNumber(props.max) : Number.MAX_SAFE_INTEGER

  return { max, min, precision, step }
}

function formatWithPrecision(num: number, precision: number) {
  if (Number.isNaN(num)) return '0'
  if (precision <= 0) return Math.round(num).toString()

  return num.toFixed(precision).replace(/\.?0+$/, '')
}

type FieldValueInput = {
  formatValue: (num: number) => string
  value: InputProps['value']
}

function useNumberFieldValue({ formatValue, value }: FieldValueInput) {
  const [inputValue, setInputValue] = useState<string>(() => value?.toString() || '0')
  const [numericValue, setNumericValue] = useState<number>(value ? parseNumber(value) : 0)

  useEffect(() => {
    if (value === undefined) return

    const nextValue = parseNumber(value)
    if (Number.isNaN(nextValue)) return

    setInputValue(formatValue(nextValue))
    setNumericValue(nextValue)
  }, [value, formatValue])

  return { inputValue, numericValue, setInputValue, setNumericValue }
}

type FieldHandlerInput = {
  disabled: boolean
  limits: NumberLimits
  onChange: InputProps['onChange']
  onKeyDown: InputProps['onKeyDown']
  state: ReturnType<typeof useNumberFieldValue>
  formatValue: (num: number) => string
}

function blurValue(inputValue: string, numericValue: number) {
  if (BLANK_ENTRIES.includes(inputValue)) return 0

  const parsedValue = parseNumber(inputValue)

  return Number.isNaN(parsedValue) ? numericValue : parsedValue
}

function useCommitValue(input: FieldHandlerInput) {
  const { formatValue, limits, onChange, state } = input

  return (nextValue: number) => {
    const clampedValue = Math.max(limits.min, Math.min(limits.max, nextValue))
    state.setInputValue(formatValue(clampedValue))
    state.setNumericValue(clampedValue)
    onChange?.(clampedValue)
  }
}

function useNumberFieldHandlers(input: FieldHandlerInput) {
  const { disabled, limits, onChange, onKeyDown, state } = input
  const { inputValue, numericValue, setInputValue, setNumericValue } = state
  const commitValue = useCommitValue(input)

  const handleInputChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const nextInputValue = event.target.value
    const nextValue = parseNumber(nextInputValue)
    setInputValue(nextInputValue)

    if (BLANK_ENTRIES.includes(nextInputValue) || Number.isNaN(nextValue)) return

    setNumericValue(nextValue)
    onChange?.(nextValue)
  }

  const handleBlur = () => commitValue(blurValue(inputValue, numericValue))

  const handleStep = (direction: 1 | -1) => {
    if (disabled) return

    const digits = Math.max(limits.precision, MIN_STEP_PRECISION)
    commitValue(Number((numericValue + limits.step * direction).toFixed(digits)))
  }

  const handleKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    onKeyDown?.(event)

    const direction = STEP_KEYS[event.key]
    const isHandled = event.defaultPrevented || disabled || !direction
    if (isHandled) return

    event.preventDefault()
    handleStep(direction)
  }

  return { handleBlur, handleInputChange, handleKeyDown, handleStep }
}

type StepButtonProps = {
  direction: 1 | -1
  disabled: boolean
  size: keyof typeof iconSizes
  onStep: (direction: 1 | -1) => void
}

function StepButton({ direction, disabled, onStep, size }: StepButtonProps) {
  const Icon = direction === 1 ? Plus : Minus

  return (
    <Button
      type="button"
      variant="ghost"
      compact
      onClick={() => onStep(direction)}
      disabled={disabled}
      aria-label={direction === 1 ? 'Increase value' : 'Decrease value'}
      className="shrink-0"
    >
      <Icon className={iconSizes[size]} />
    </Button>
  )
}

type NumberFieldProps = Omit<InputProps, OverriddenKeys> & {
  handlers: ReturnType<typeof useNumberFieldHandlers>
  inputValue: string
  size: keyof typeof iconSizes
}

function NumberField({ handlers, inputValue, size, ...props }: NumberFieldProps) {
  return (
    <input
      data-setting-primary-control="true"
      {...props}
      value={inputValue}
      onChange={handlers.handleInputChange}
      onBlur={handlers.handleBlur}
      onKeyDown={handlers.handleKeyDown}
      type="text"
      inputMode="decimal"
      className={cn(
        fieldHeights[size],
        numberInputTextSize[size],
        numberInputFieldPadding[size],
        'min-w-[5ch] flex-1 rounded-md border border-border bg-muted text-center tabular-nums text-foreground outline-none placeholder:text-muted-foreground disabled:opacity-50',
      )}
    />
  )
}

export default function NumberInput({
  size = 'sm',
  value,
  onChange,
  className,
  disabled = false,
  onKeyDown,
  ...props
}: InputProps) {
  const limits = numberLimits(props)
  const formatValue = useCallback(
    (num: number) => formatWithPrecision(num, limits.precision),
    [limits.precision],
  )
  const state = useNumberFieldValue({ formatValue, value })
  const handlers = useNumberFieldHandlers({
    disabled,
    formatValue,
    limits,
    onChange,
    onKeyDown,
    state,
  })
  const canDecrement = !disabled && state.numericValue > limits.min
  const canIncrement = !disabled && state.numericValue < limits.max

  return (
    <div data-slot="number-input" className={cn('flex items-center gap-1', className)}>
      <StepButton
        direction={-1}
        disabled={!canDecrement}
        onStep={handlers.handleStep}
        size={size}
      />
      <NumberField
        {...props}
        disabled={disabled}
        handlers={handlers}
        inputValue={state.inputValue}
        size={size}
      />
      <StepButton direction={1} disabled={!canIncrement} onStep={handlers.handleStep} size={size} />
    </div>
  )
}
