import type { NativeReadout } from '@/features/window/native-chrome/types/native-readout'
import type { NativeRowDrop } from '@/features/window/native-chrome/types/native-row-drop'
import type { NativeRowAction } from '@/features/window/native-chrome/types/native-row-action'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import type { HostDotState } from '@/features/hosts/types'
import type { Project } from '@/lib/types'

export type NativeSidebar = {
  focusedChatId: string | null
  activeProjectId: string | null
  projects: Project[]
  hosts: { id: string; name: string; state: HostDotState }[]
  rows: SidebarRow[]
  active: { id: string }[]
  collapsed: string[]
  actions: Record<string, NativeRowAction[]>
  drop: NativeRowDrop | null
  readout: NativeReadout | null
}
