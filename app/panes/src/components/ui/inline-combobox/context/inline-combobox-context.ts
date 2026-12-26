import { createContext, useContext } from 'react'

import { useComboboxContext } from '@ariakit/react'

import type { InlineComboboxContextValue } from './inline-combobox-context-value'

export const InlineComboboxContext = createContext<InlineComboboxContextValue>(
  null as unknown as InlineComboboxContextValue,
)

export const useInlineComboboxContext = () => useContext(InlineComboboxContext)

export function useRequiredComboboxStore() {
  const store = useComboboxContext()
  if (!store) throw new Error('Inline combobox parts must render inside <InlineCombobox>')

  return store
}
