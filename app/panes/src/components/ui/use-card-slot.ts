import { mergeProps } from '@base-ui/react/merge-props'
import { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

const DIV = 'div'
const SLOT_ATTRIBUTE = 'data-slot'

export function useCardSlot(
  slot: string,
  baseClassName: string,
  { className, render, ...props }: useRender.ComponentProps<typeof DIV>,
): React.ReactElement {
  const defaultProps = { className: cn(baseClassName, className), [SLOT_ATTRIBUTE]: slot }

  return useRender({
    defaultTagName: DIV,
    props: mergeProps<typeof DIV>(defaultProps, props),
    render,
  })
}
