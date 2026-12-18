'use client'

import * as React from 'react'

import { cn } from '@/lib/styling/class-names'

import {
  useInlineComboboxContext,
  useRequiredComboboxStore,
} from './context/inline-combobox-context'
import { comboboxItemVariants } from './group/inline-combobox-item-variants'

function useRegisterEmpty() {
  const { setHasEmpty } = useInlineComboboxContext()

  React.useEffect(() => {
    setHasEmpty(true)

    return () => setHasEmpty(false)
  }, [setHasEmpty])
}

export function InlineComboboxEmpty({ children, className }: React.HTMLAttributes<HTMLDivElement>) {
  const items = useRequiredComboboxStore().useState('items')

  useRegisterEmpty()

  if (items.length > 0) return null

  return (
    <div className={cn(comboboxItemVariants({ interactive: false }), className)}>{children}</div>
  )
}
