import type { Input as InputPrimitive } from '@base-ui/react/input'
import type { Icon } from '@phosphor-icons/react'
import type * as React from 'react'

export type InputProps = Omit<
  InputPrimitive.Props & React.RefAttributes<HTMLInputElement>,
  'size'
> & {
  size?: 'sm' | 'default' | 'lg' | number
  unstyled?: boolean
  nativeInput?: boolean
  leftIcon?: Icon | React.ComponentType<{ className?: string }>
}
