import { create } from 'zustand'
import type { BottomPaneTab } from '@/features/window/stores/ui/bottom-pane-tab'
import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'
import { TerminalFocusRegistry } from '@/features/window/stores/focus/terminal-focus-registry'
import type { UiState } from '@/features/window/stores/ui/ui-state'

const DEFAULT_SIDEBAR_WIDTH = 260
const DEFAULT_BOTTOM_PANE_HEIGHT = 240
const DEFAULT_SETTINGS_TAB: SettingsTab = 'appearance'
const DEFAULT_BOTTOM_TAB: BottomPaneTab = 'terminal'

const terminalFocus = new TerminalFocusRegistry()

type SetUIState = (partial: Partial<UiState>) => void

function layoutSlice(
  set: SetUIState,
): Pick<
  UiState,
  | 'sidebarWidth'
  | 'bottomPaneHeight'
  | 'setBottomPaneHeight'
  | 'isSidebarVisible'
  | 'setIsSidebarVisible'
  | 'isBottomPaneVisible'
  | 'setIsBottomPaneVisible'
  | 'activeSidebarView'
  | 'setActiveSidebarView'
  | 'sidebarActivityItem'
  | 'setSidebarActivityItem'
  | 'activeView'
  | 'setActiveView'
  | 'activeRightSidebarView'
  | 'setActiveRightSidebarView'
  | 'isRightSidebarVisible'
  | 'setIsRightSidebarVisible'
> {
  return {
    sidebarWidth: DEFAULT_SIDEBAR_WIDTH,
    bottomPaneHeight: DEFAULT_BOTTOM_PANE_HEIGHT,
    setBottomPaneHeight: (h) => set({ bottomPaneHeight: h }),
    isSidebarVisible: true,
    setIsSidebarVisible: (v) => set({ isSidebarVisible: v }),
    isBottomPaneVisible: false,
    setIsBottomPaneVisible: (v) => set({ isBottomPaneVisible: v }),
    activeSidebarView: null,
    setActiveSidebarView: (view) => set({ activeSidebarView: view }),
    sidebarActivityItem: null,
    setSidebarActivityItem: (item) => set({ sidebarActivityItem: item }),
    activeView: null,
    setActiveView: (view) => set({ activeView: view }),
    activeRightSidebarView: null,
    setActiveRightSidebarView: (view) => set({ activeRightSidebarView: view }),
    isRightSidebarVisible: false,
    setIsRightSidebarVisible: (v) => set({ isRightSidebarVisible: v }),
  }
}

function settingsSlice(
  set: SetUIState,
): Pick<
  UiState,
  | 'settingsInitialTab'
  | 'setSettingsInitialTab'
  | 'isSettingsOpen'
  | 'setIsSettingsOpen'
  | 'isSettingsDialogVisible'
  | 'setIsSettingsDialogVisible'
  | 'openSettingsDialog'
  | 'isHostPickerOpen'
  | 'setIsHostPickerOpen'
> {
  return {
    settingsInitialTab: DEFAULT_SETTINGS_TAB,
    setSettingsInitialTab: (tab) => set({ settingsInitialTab: tab }),
    isSettingsOpen: false,
    setIsSettingsOpen: (open) => set({ isSettingsOpen: open }),
    isSettingsDialogVisible: false,
    setIsSettingsDialogVisible: (v) => set({ isSettingsOpen: v, isSettingsDialogVisible: v }),
    openSettingsDialog: (tab) =>
      set({ isSettingsOpen: true, settingsInitialTab: tab ?? DEFAULT_SETTINGS_TAB }),
    isHostPickerOpen: false,
    setIsHostPickerOpen: (open) => set({ isHostPickerOpen: open }),
  }
}

function bottomTabSlice(
  set: SetUIState,
): Pick<
  UiState,
  'activeBottomTab' | 'setActiveBottomTab' | 'bottomPaneActiveTab' | 'setBottomPaneActiveTab'
> {
  return {
    activeBottomTab: DEFAULT_BOTTOM_TAB,
    setActiveBottomTab: (tab) => set({ activeBottomTab: tab, bottomPaneActiveTab: tab }),
    bottomPaneActiveTab: DEFAULT_BOTTOM_TAB,
    setBottomPaneActiveTab: (tab) => set({ bottomPaneActiveTab: tab, activeBottomTab: tab }),
  }
}

function overlaySlice(
  set: SetUIState,
): Pick<
  UiState,
  | 'isQuickOpenVisible'
  | 'setIsQuickOpenVisible'
  | 'isAgentLauncherVisible'
  | 'setIsAgentLauncherVisible'
  | 'isGlobalSearchVisible'
  | 'setIsGlobalSearchVisible'
  | 'isProjectPickerVisible'
  | 'setIsProjectPickerVisible'
> {
  return {
    isQuickOpenVisible: false,
    setIsQuickOpenVisible: (v) => set({ isQuickOpenVisible: v }),
    isAgentLauncherVisible: false,
    setIsAgentLauncherVisible: (v) => set({ isAgentLauncherVisible: v }),
    isGlobalSearchVisible: false,
    setIsGlobalSearchVisible: (v) => set({ isGlobalSearchVisible: v }),
    isProjectPickerVisible: false,
    setIsProjectPickerVisible: (v) => set({ isProjectPickerVisible: v }),
  }
}

export const useUIState = create<UiState>((set) => ({
  ...layoutSlice(set),
  ...settingsSlice(set),
  ...bottomTabSlice(set),
  ...overlaySlice(set),
  registerTerminalFocus: (id, fn) => terminalFocus.register(id, fn),
  clearTerminalFocus: (id) => terminalFocus.clear(id),
  requestTerminalFocus: () => terminalFocus.requestFocus(),
}))
