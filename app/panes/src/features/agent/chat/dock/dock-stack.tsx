import type { ReactNode, Ref } from 'react'

interface DockStackProps {
  blank: boolean
  dockRef: Ref<HTMLDivElement>
  notes?: ReactNode
  pickers?: ReactNode
  topTray?: ReactNode
  pill: ReactNode
  bottomTray?: ReactNode
  footer?: ReactNode
  alert?: ReactNode
}

export function DockStack({
  blank,
  dockRef,
  notes,
  pickers,
  topTray,
  pill,
  bottomTray,
  footer,
  alert,
}: DockStackProps) {
  return (
    <div
      ref={blank ? undefined : dockRef}
      className={blank ? 'docframe' : 'dock'}
      data-swipe="handle"
    >
      {notes}
      {pickers}
      {topTray}
      {pill}
      {bottomTray}
      {footer}
      {alert}
    </div>
  )
}
