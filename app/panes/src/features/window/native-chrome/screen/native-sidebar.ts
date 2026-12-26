import type { NativeReadout } from '@/features/window/native-chrome/native-readout'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { TreeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'

type NativeRowAction = {
  id: string
  title: string
  icon: string
  destructive: boolean
  enabled: boolean
  confirm: { title: string; message: string; confirmLabel?: string } | null
}

export type NativeSidebar = {
  focusedChatId: string | null
  activeProjectId: string | null
  projects: HostedSpace[]
  hosts: { id: string; name: string; state: HostDotState }[]
  rows: SidebarRow[]
  active: { id: string }[]
  collapsed: string[]
  actions: Record<string, NativeRowAction[]>
  drop: TreeDropTargets | null
  readout: NativeReadout | null
}
