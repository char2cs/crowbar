import type { NativeReadout } from '@/features/window/native-chrome/types/control/native-readout'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import type { Project } from '@/lib/project/project'

export type NativeSidebar = {
  focusedChatId: string | null
  activeProjectId: string | null
  projects: Project[]
  hosts: { id: string; name: string; state: HostDotState }[]
  rows: SidebarRow[]
  active: { id: string }[]
  collapsed: string[]
  readout: NativeReadout | null
}
