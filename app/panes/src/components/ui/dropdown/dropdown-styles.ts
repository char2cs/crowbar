import { cva } from 'class-variance-authority'
import { buttonVariants } from '@/components/ui/button/button-variants'
import type { DropdownTriggerVariant } from '@/components/ui/dropdown/dropdown-trigger-variant'
import { cn } from '@/lib/styling/class-names'

const DEFAULT_VARIANT = 'default'

const TRIGGER_SHARED = 'min-w-0 gap-1 rounded-lg px-2 text-muted-foreground'

const dropdownTriggerVariants = cva('', {
  variants: {
    variant: {
      [DEFAULT_VARIANT]: cn(buttonVariants({ variant: DEFAULT_VARIANT }), TRIGGER_SHARED),
      ghost: cn(buttonVariants({ variant: 'ghost' }), TRIGGER_SHARED),
    },
  },
  defaultVariants: {
    variant: DEFAULT_VARIANT,
  },
})

export const dropdownRootVariants = cva(
  'pointer-events-auto fixed z-[10040] min-w-[240px] max-w-[min(480px,calc(100vw-16px))] select-none overflow-y-auto rounded-xl border border-border bg-card/95 p-1 shadow-[0_14px_30px_-24px_rgba(0,0,0,0.45)] backdrop-blur-sm [overscroll-behavior:contain]',
)

export const dropdownItemVariants = cva(
  'ui-font ui-text-sm flex w-full items-center justify-between gap-3 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-left text-foreground transition-colors',
  {
    variants: {
      disabled: {
        true: 'cursor-not-allowed opacity-50',
        false: 'cursor-pointer hover:bg-muted',
      },
      focused: {
        true: 'bg-muted',
        false: '',
      },
    },
    defaultVariants: {
      disabled: false,
      focused: false,
    },
  },
)

export const dropdownSectionLabelVariants = cva(
  'ui-font ui-text-sm px-2.5 py-1 text-muted-foreground',
)

const DROPDOWN_ITEM_BASE = dropdownItemVariants()

export function dropdownTriggerClassName(
  className?: string,
  variant: DropdownTriggerVariant = DEFAULT_VARIANT,
) {
  return cn(dropdownTriggerVariants({ variant }), className)
}

export function dropdownItemClassName(className?: string) {
  return cn(DROPDOWN_ITEM_BASE, className)
}
