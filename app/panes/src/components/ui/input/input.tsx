'use client'

import { Input as InputPrimitive } from '@base-ui/react/input'
import type * as React from 'react'
import type { InputProps } from '@/components/ui/input/input-props'
import { cn } from '@/lib/styling/class-names'

const SMALL = 'sm'
const DEFAULT = 'default'

const FIELD_CLASS =
  'h-8.5 w-full min-w-0 rounded-[inherit] px-[calc(--spacing(3)-1px)] leading-8.5 outline-none [transition:background-color_5000000s_ease-in-out_0s] placeholder:text-muted-foreground/72 sm:h-7.5 sm:leading-7.5'
const GROWS_CLASS =
  'pointer-coarse:h-auto pointer-coarse:min-h-8.5 pointer-coarse:leading-normal sm:pointer-coarse:min-h-7.5'
const SEARCH_CLASS =
  '[&::-webkit-search-cancel-button]:appearance-none [&::-webkit-search-decoration]:appearance-none [&::-webkit-search-results-button]:appearance-none [&::-webkit-search-results-decoration]:appearance-none'
const FILE_CLASS =
  'text-muted-foreground file:me-3 file:bg-transparent file:font-medium file:text-foreground file:text-sm'
export const FIELD_FOCUS_CLASS =
  'ring-ring/24 has-focus-visible:border-ring has-focus-visible:ring-[3px]'
const CONTROL_CLASS = cn(
  FIELD_FOCUS_CLASS,
  'relative inline-flex w-full rounded-lg border border-input bg-background not-dark:bg-clip-padding text-base text-foreground shadow-xs/5 transition-shadow before:pointer-events-none before:absolute before:inset-0 before:rounded-[calc(var(--radius-lg)-1px)] not-has-disabled:not-has-focus-visible:not-has-aria-invalid:before:shadow-[0_1px_--theme(--color-black/4%)] has-focus-visible:has-aria-invalid:border-destructive/64 has-focus-visible:has-aria-invalid:ring-destructive/16 has-aria-invalid:border-destructive/36 has-autofill:bg-foreground/4 has-disabled:opacity-64 has-[:disabled,:focus-visible,[aria-invalid]]:shadow-none sm:text-sm dark:bg-input/32 dark:has-autofill:bg-foreground/8 dark:has-aria-invalid:ring-destructive/24 dark:not-has-disabled:not-has-focus-visible:not-has-aria-invalid:before:shadow-[0_-1px_--theme(--color-white/6%)]',
)

type InputFieldProps = Omit<InputProps, 'className' | 'leftIcon' | 'unstyled'> & {
  inputClassName: string
}

function fieldClassName(props: Pick<InputProps, 'leftIcon' | 'size' | 'type'>) {
  const { leftIcon, size, type } = props

  return cn(
    FIELD_CLASS,
    GROWS_CLASS,
    size === SMALL &&
      'h-7.5 px-[calc(--spacing(2.5)-1px)] leading-7.5 pointer-coarse:min-h-7.5 sm:h-6.5 sm:leading-6.5 sm:pointer-coarse:min-h-6.5',
    size === 'lg' &&
      'h-9.5 leading-9.5 pointer-coarse:min-h-9.5 sm:h-8.5 sm:leading-8.5 sm:pointer-coarse:min-h-8.5',
    leftIcon && (size === SMALL ? 'ps-7' : 'ps-8'),
    type === 'search' && SEARCH_CLASS,
    type === 'file' && FILE_CLASS,
  )
}

function InputField({ inputClassName, nativeInput, size, style, ...props }: InputFieldProps) {
  const sizeAttribute = typeof size === 'number' ? size : undefined

  if (nativeInput) {
    const nativeStyle = typeof style === 'function' ? undefined : style

    return (
      <input
        className={inputClassName}
        data-slot="input"
        size={sizeAttribute}
        style={nativeStyle}
        {...props}
      />
    )
  }

  return (
    <InputPrimitive
      className={inputClassName}
      data-slot="input"
      size={sizeAttribute}
      style={style}
      {...props}
    />
  )
}

export function Input({
  className,
  size = DEFAULT,
  unstyled = false,
  nativeInput = false,
  style,
  leftIcon: LeftIcon,
  ...props
}: InputProps): React.ReactElement {
  const inputClassName = fieldClassName({ leftIcon: LeftIcon, size, type: props.type })
  const iconClassName = cn(
    'pointer-events-none absolute inset-y-0 my-auto size-4 shrink-0 text-muted-foreground',
    size === SMALL ? 'start-2 size-3.5' : 'start-2.5',
  )
  const controlClassName = cn(!unstyled && CONTROL_CLASS, className) || undefined

  return (
    <span className={controlClassName} data-size={size} data-slot="input-control">
      {LeftIcon ? <LeftIcon aria-hidden="true" className={iconClassName} /> : null}
      <InputField
        inputClassName={inputClassName}
        nativeInput={nativeInput}
        size={size}
        style={style}
        {...props}
      />
    </span>
  )
}
