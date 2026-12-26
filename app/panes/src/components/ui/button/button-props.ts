import type { useRender } from '@base-ui/react/use-render'
import type { VariantProps } from 'class-variance-authority'
import type { buttonVariants } from '@/components/ui/button/button-variants'

export interface ButtonProps extends useRender.ComponentProps<'button'> {
  variant?: VariantProps<typeof buttonVariants>['variant']
  size?: VariantProps<typeof buttonVariants>['size']
  pill?: boolean
  loading?: boolean
  active?: boolean
  compact?: boolean
  tooltip?: string
  shortcut?: string
  tooltipSide?: 'top' | 'right' | 'bottom' | 'left'
  commandId?: string
}
