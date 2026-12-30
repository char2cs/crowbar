import type { ReactElement } from 'react'

export interface PlusItem {
  id: string
  label: string
  icon: ReactElement
  glyph: string
  checked?: boolean
  hint?: string
  disabled?: boolean
  takesKeyboard?: boolean
  divider?: boolean
  run(): void
}
