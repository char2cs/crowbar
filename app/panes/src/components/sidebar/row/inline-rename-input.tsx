import { useEffect, useRef, type FocusEvent, type KeyboardEvent, type RefObject } from 'react'
import { cn } from '@/lib/styling/class-names'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

interface InlineRenameInputProps {
  defaultValue: string
  mono?: boolean
  placeholder?: string
  className?: string
  onConfirm: (value: string) => void | Promise<void>
  onCancel: () => void
  cancelOnBlur?: boolean
  errorId?: string
}

type RenameActions = Pick<InlineRenameInputProps, 'onConfirm' | 'onCancel' | 'cancelOnBlur'>

function useSelectOnMount(ref: RefObject<HTMLInputElement | null>) {
  useEffect(() => {
    const input = ref.current
    if (!input) return
    input.focus()
    input.select()
    input.scrollIntoView({ block: 'nearest' })
  }, [ref])
}

function useRenameActions(
  { onConfirm, onCancel, cancelOnBlur }: RenameActions,
  ref: RefObject<HTMLInputElement | null>,
) {
  const handledRef = useRef(false)
  const reopen = () => {
    handledRef.current = false
    ref.current?.focus()
  }
  const tryConfirm = (value: string) => {
    const trimmed = value.trim()
    if (!trimmed) return onCancel()
    const settled = onConfirm(trimmed)
    if (!settled) return
    void settled.catch(reopen)
  }
  const confirmOnEnter = (e: KeyboardEvent<HTMLInputElement>) => {
    e.preventDefault()
    if (handledRef.current) return
    handledRef.current = true
    tryConfirm(e.currentTarget.value)
  }
  const cancelOnEscape = (e: KeyboardEvent<HTMLInputElement>) => {
    e.preventDefault()
    handledRef.current = true
    onCancel()
  }
  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter') return confirmOnEnter(e)
    if (e.key === 'Escape') cancelOnEscape(e)
  }
  const handleBlur = (e: FocusEvent<HTMLInputElement>) => {
    if (handledRef.current) return
    if (cancelOnBlur) return onCancel()
    tryConfirm(e.currentTarget.value)
  }
  return { handleKeyDown, handleBlur }
}

export function InlineRenameInput({
  defaultValue,
  mono,
  placeholder,
  className,
  onConfirm,
  onCancel,
  cancelOnBlur,
  errorId,
}: InlineRenameInputProps) {
  const ref = useRef<HTMLInputElement>(null)
  useSelectOnMount(ref)
  const { handleKeyDown, handleBlur } = useRenameActions({ onConfirm, onCancel, cancelOnBlur }, ref)

  return (
    <input
      {...LITERAL_TEXT}
      ref={ref}
      type="text"
      data-blur-on-shell-press
      defaultValue={defaultValue}
      placeholder={placeholder}
      onKeyDown={handleKeyDown}
      onBlur={handleBlur}
      aria-invalid={errorId ? true : undefined}
      aria-describedby={errorId}
      className={cn(
        'min-w-0 flex-1 truncate bg-transparent text-left text-[length:calc(13px*var(--app-ui-scale))] font-medium outline-none',
        mono && 'font-mono',
        className,
      )}
    />
  )
}
