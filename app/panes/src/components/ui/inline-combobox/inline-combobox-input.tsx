'use client'

import * as React from 'react'

import { Combobox } from '@ariakit/react'
import { useComposedRef } from 'platejs/react'

import { cn } from '@/lib/styling/class-names'

import {
  useInlineComboboxContext,
  useRequiredComboboxStore,
} from './context/inline-combobox-context'

const ZERO_WIDTH_SPACE = '​'

type InlineComboboxInputProps = React.HTMLAttributes<HTMLInputElement> & {
  ref?: React.RefObject<HTMLInputElement | null>
}

export function InlineComboboxInput({
  className,
  ref: propRef,
  ...props
}: InlineComboboxInputProps) {
  const { inputProps, inputRef: contextRef, showTrigger, trigger } = useInlineComboboxContext()
  const store = useRequiredComboboxStore()
  const value = store.useState('value')
  const ref = useComposedRef(propRef, contextRef)

  return (
    <>
      {showTrigger && trigger}

      <span className="relative min-h-[1lh]">
        <span className="invisible overflow-hidden text-nowrap" aria-hidden="true">
          {value || ZERO_WIDTH_SPACE}
        </span>

        <Combobox
          ref={ref}
          className={cn('absolute top-0 left-0 size-full bg-transparent outline-none', className)}
          value={value}
          autoSelect
          {...inputProps}
          {...props}
        />
      </span>
    </>
  )
}
