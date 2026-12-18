import type { Dispatch, RefObject } from 'react'

import type { UseComboboxInputResult } from '@platejs/combobox/react'

import type { InlineComboboxFilter } from '../inline-combobox-filter'

export type InlineComboboxContextValue = {
  filter: InlineComboboxFilter | false
  inputProps: UseComboboxInputResult['props']
  inputRef: RefObject<HTMLInputElement | null>
  removeInput: UseComboboxInputResult['removeInput']
  showTrigger: boolean
  trigger: string
  setHasEmpty: Dispatch<boolean>
}
