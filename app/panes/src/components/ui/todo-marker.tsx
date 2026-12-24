'use client'

import { type PlateElementProps, useReadOnly } from 'platejs/react'
import { useTodoListElement, useTodoListElementState } from '@platejs/list/react'
import { Checkbox } from '@/components/ui/toggle/checkbox'
import { cn } from '@/lib/styling/class-names'

export function TodoMarker(props: PlateElementProps) {
  const state = useTodoListElementState({ element: props.element })
  const { checkboxProps } = useTodoListElement(state)
  const readOnly = useReadOnly()

  return (
    <div contentEditable={false}>
      <Checkbox
        className={cn('-left-6 absolute top-1', readOnly && 'pointer-events-none')}
        {...checkboxProps}
      />
    </div>
  )
}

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
