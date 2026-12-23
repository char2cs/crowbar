import type { NativeReadout } from '@/features/window/native-chrome/types/control/native-readout'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import type { HostedSpace } from '@/core/entities/wire/hosted-space'

export type NativeSidebar = {
  focusedChatId: string | null
  activeProjectId: string | null
  projects: HostedSpace[]
  hosts: { id: string; name: string; state: HostDotState }[]
  rows: SidebarRow[]
  active: { id: string }[]
  collapsed: string[]
  readout: NativeReadout | null
}
