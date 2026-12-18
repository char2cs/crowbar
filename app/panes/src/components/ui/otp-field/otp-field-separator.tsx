'use client'

import { OTPField as OTPFieldPrimitive } from '@base-ui/react/otp-field'
import type React from 'react'
import { Separator } from '@/components/ui/decoration/separator'
import { cn } from '@/lib/styling/class-names'

const SEPARATOR_CLASS =
  'rounded-full bg-input data-[orientation=horizontal]:h-0.5 data-[orientation=horizontal]:w-3'

export function OtpFieldSeparator({
  className,
  ...props
}: React.ComponentProps<typeof Separator>): React.ReactElement {
  const separator = (
    <Separator className={cn(SEPARATOR_CLASS, className)} orientation="horizontal" {...props} />
  )

  return <OTPFieldPrimitive.Separator render={separator} />
}
