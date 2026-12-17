import type * as React from 'react'

export type TableToolbarAction = {
  icon: React.ReactNode
  tooltip: string
  onClick?: VoidFunction
}
