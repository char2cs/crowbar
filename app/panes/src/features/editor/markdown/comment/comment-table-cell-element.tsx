'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'

export function CommentTableCellElement(props: PlateElementProps) {
  return (
    <PlateElement
      {...props}
      as="td"
      className="border-border border-r px-2 py-1 align-top last:border-r-0"
    />
  )
}
