'use client'

import type { PlateElementProps } from 'platejs/react'
import { Checkbox } from '@/components/ui/toggle/checkbox'

export function TodoMarkerStatic({ element }: PlateElementProps) {
  return (
    <div contentEditable={false}>
      <Checkbox
        className="-left-6 pointer-events-none absolute top-1"
        checked={element.checked as boolean}
        readOnly
      />
    </div>
  )
}
