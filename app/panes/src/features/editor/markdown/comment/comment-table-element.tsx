'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'

export function CommentTableElement({ children, ...props }: PlateElementProps) {
  return (
    <PlateElement
      {...props}
      as="table"
      className="my-2 w-full table-fixed border-collapse overflow-hidden rounded-md border border-border text-sm"
    >
      <tbody>{children}</tbody>
    </PlateElement>
  )
}
