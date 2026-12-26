import type { Checkbox as CheckboxPrimitive } from '@base-ui/react/checkbox'
import type React from 'react'

export type CheckboxRootProps = CheckboxPrimitive.Root.Props & {
  checked?: boolean
  onChange?: React.Dispatch<boolean> | React.Dispatch<React.SetStateAction<boolean>>
  ariaLabel?: string
}
