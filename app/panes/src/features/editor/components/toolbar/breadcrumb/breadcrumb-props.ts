import type { ReactNode } from 'react'

export interface BreadcrumbProps {
  paneId?: string
  bufferId?: string
  editorViewKey?: string | null
  filePathOverride?: string
  rightContent?: ReactNode
  extraLeftContent?: ReactNode
  showDefaultActions?: boolean
  interactive?: boolean
  showPath?: boolean
  onFind?: () => void
}
