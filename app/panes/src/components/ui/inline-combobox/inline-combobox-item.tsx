'use client'

import * as React from 'react'

import { type ComboboxItemProps, ComboboxItem } from '@ariakit/react'

import { cn } from '@/lib/styling/class-names'

import {
  useInlineComboboxContext,
  useRequiredComboboxStore,
} from './context/inline-combobox-context'
import { comboboxItemVariants } from './group/inline-combobox-item-variants'

type InlineComboboxItemProps = {
  focusEditor?: boolean
  group?: string
  keywords?: string[]
  label?: string
} & ComboboxItemProps &
  Required<Pick<ComboboxItemProps, 'value'>>

export function InlineComboboxItem({
  className,
  focusEditor = true,
  group,
  keywords,
  label,
  onClick,
  ...props
}: InlineComboboxItemProps) {
  const { value } = props
  const { filter, removeInput } = useInlineComboboxContext()
  const store = useRequiredComboboxStore()
  const search = filter && store.useState('value')

  const visible = React.useMemo(
    () => !filter || filter({ group, keywords, label, value }, search as string),
    [filter, group, keywords, label, value, search],
  )

  if (!visible) return null

  const handleClick: ComboboxItemProps['onClick'] = (event) => {
    removeInput(focusEditor)
    onClick?.(event)
  }

  return (
    <ComboboxItem
      className={cn(comboboxItemVariants(), className)}
      onClick={handleClick}
      {...props}
    />
  )
}
