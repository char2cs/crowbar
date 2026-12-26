'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'

export function CommentTableRowElement(props: PlateElementProps) {
  return <PlateElement {...props} as="tr" className="border-border border-b last:border-b-0" />
}
