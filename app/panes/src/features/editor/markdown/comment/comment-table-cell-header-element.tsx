'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'

export function CommentTableCellHeaderElement(props: PlateElementProps) {
  return (
    <PlateElement
      {...props}
      as="th"
      className="border-border border-r bg-muted/40 px-2 py-1 text-left font-semibold align-top last:border-r-0"
    />
  )
}
