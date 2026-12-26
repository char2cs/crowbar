'use client'

import { Radio as RadioPrimitive } from '@base-ui/react/radio'
import { RadioGroup as RadioGroupPrimitive } from '@base-ui/react/radio-group'
import type React from 'react'
import { cn } from '@/lib/styling/class-names'

export function RadioGroup({ className, ...props }: RadioGroupPrimitive.Props): React.ReactElement {
  return (
    <RadioGroupPrimitive
      className={cn('flex flex-col gap-3', className)}
      data-slot="radio-group"
      {...props}
    />
  )
}

export { RadioGroupPrimitive, RadioPrimitive }
