import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'

export type FileCardProps = PlateElementProps<TLinkElement> & {
  wsId: string
  attachmentRef: string
  filename: string
}
