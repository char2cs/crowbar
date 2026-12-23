import type { Dispatch } from 'react'
import type { SidebarView } from '@/features/layout/stores/sidebar-view'
import type { BottomPaneTab } from '@/features/window/stores/ui/bottom-pane-tab'
import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'

type SidebarActivityItem = 'file-explorer' | 'git' | 'search' | 'extensions'

export interface UiState {
  sidebarWidth: number
  bottomPaneHeight: number
  setBottomPaneHeight: Dispatch<number>
  isSidebarVisible: boolean
  setIsSidebarVisible: Dispatch<boolean>
  isBottomPaneVisible: boolean
  setIsBottomPaneVisible: Dispatch<boolean>
  activeSidebarView: SidebarView | null
  setActiveSidebarView: Dispatch<SidebarView | null>
  settingsInitialTab: SettingsTab
  setSettingsInitialTab: Dispatch<SettingsTab>
  isSettingsOpen: boolean
  isHostPickerOpen: boolean
  setIsHostPickerOpen: Dispatch<boolean>
  setIsSettingsOpen: Dispatch<boolean>
  activeBottomTab: BottomPaneTab
  setActiveBottomTab: Dispatch<BottomPaneTab>
  bottomPaneActiveTab: BottomPaneTab
  setBottomPaneActiveTab: Dispatch<BottomPaneTab>
  requestTerminalFocus(): void
  registerTerminalFocus(id: string, fn: VoidFunction): void
  clearTerminalFocus(id: string): void
  sidebarActivityItem: SidebarActivityItem | null
  setSidebarActivityItem: Dispatch<SidebarActivityItem | null>
  openSettingsDialog(tab?: SettingsTab): void
  isSettingsDialogVisible: boolean
  setIsSettingsDialogVisible: Dispatch<boolean>
  setActiveView: Dispatch<string | null>
  setActiveRightSidebarView: Dispatch<string | null>
  activeRightSidebarView: string | null
  setIsQuickOpenVisible: Dispatch<boolean>
  setIsRightSidebarVisible: Dispatch<boolean>
  activeView: string | null
  isRightSidebarVisible: boolean
  isQuickOpenVisible: boolean
  isAgentLauncherVisible: boolean
  setIsAgentLauncherVisible: Dispatch<boolean>
  isGlobalSearchVisible: boolean
  setIsGlobalSearchVisible: Dispatch<boolean>
  isProjectPickerVisible: boolean
  setIsProjectPickerVisible: Dispatch<boolean>
}
