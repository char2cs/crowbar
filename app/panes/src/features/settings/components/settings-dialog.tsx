import { useEffect, useState } from 'react'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { type SettingsTab } from '@/features/window/stores/settings-tab'
import { AppDialog as Dialog } from '@/components/ui/dialog-host/app-dialog'
import { SETTINGS_TAB_ITEMS } from '@/features/settings/components/nav/settings-tab-items'
import { SettingsPanels } from '@/features/settings/components/settings-panels'
import { SettingsSearchInput } from '@/features/settings/components/nav/settings-search-input'
import { SettingsTitle } from '@/features/settings/components/nav/settings-title'
import { AppearanceSettings } from './tabs/appearance/appearance-settings'
import { EditorSettings } from './tabs/editor/editor-settings'
import { FileTreeSettings } from './tabs/files/file-tree-settings'
import { TerminalSettings } from './tabs/terminal/terminal-settings'
import { BrowserSettings } from './tabs/browser/browser-settings'
import { ProvidersSettings } from './tabs/provider/providers-settings'
import { ExtensionsTab } from './extensions/extensions-tab'
import { DeveloperSettings } from './tabs/developer/developer-settings'
import { KeybindingsSettings } from './tabs/keybinding/keybindings-settings'
import { ActiveSessionsSettings } from './tabs/device/active-sessions-settings'
import { HostsSettings } from './tabs/device/hosts-settings'
import { DevicesSettings } from './tabs/device/devices-settings'

interface DialogOpenState {
  isOpen: boolean
}

interface SettingsDialogProps extends DialogOpenState {
  onClose: () => void
}

const DIALOG_CLASS_NAMES = {
  modal:
    'h-[74vh] max-h-[820px] w-[90vw] max-w-[1120px] min-w-0 border-0 max-[720px]:h-[86vh] max-[720px]:w-[calc(100vw-32px)] [&>div:first-child]:border-b-0',
  header: 'max-[720px]:grid max-[720px]:grid-cols-[minmax(0,1fr)_auto] max-[720px]:gap-2',
  title: 'max-[720px]:min-w-0',
  headerActions: 'max-[720px]:min-w-0',
  content: 'flex p-0',
}

function useDialogTab({ isOpen }: DialogOpenState) {
  const settingsInitialTab = useUIState((s) => s.settingsInitialTab)
  const setSettingsInitialTab = useUIState((s) => s.setSettingsInitialTab)
  const [activeTab, setActiveTab] = useState<SettingsTab>('appearance')

  useEffect(() => {
    if (!isOpen) return
    setActiveTab(settingsInitialTab)
  }, [settingsInitialTab, isOpen])

  const changeTab = (tab: SettingsTab) => {
    setActiveTab(tab)
    setSettingsInitialTab(tab)
  }
  return { activeTab, changeTab }
}

function useClearSearchOnClose({ isOpen }: DialogOpenState) {
  const clearSearch = useSettingsStore((state) => state.clearSearch)
  useEffect(() => {
    if (isOpen) return clearSearch
  }, [isOpen, clearSearch])
}

const SettingsDialog = ({ isOpen, onClose }: SettingsDialogProps) => {
  const { activeTab, changeTab } = useDialogTab({ isOpen })
  useClearSearchOnClose({ isOpen })

  if (!isOpen) return null

  const tabs = { tabs: SETTINGS_TAB_ITEMS, activeTab, onTabChange: changeTab }
  return (
    <Dialog
      onClose={onClose}
      title={<SettingsTitle {...tabs} />}
      headerActions={<SettingsSearchInput className="w-64 max-[720px]:w-44 max-[520px]:w-32" />}
      classNames={DIALOG_CLASS_NAMES}
    >
      <SettingsPanels {...tabs}>
        <SettingsTabContent tab={activeTab} />
      </SettingsPanels>
    </Dialog>
  )
}

function SettingsTabContent({ tab }: { tab: SettingsTab }) {
  switch (tab) {
    case 'appearance':
      return <AppearanceSettings />
    case 'editor':
      return <EditorSettings />
    case 'file-explorer':
      return <FileTreeSettings />
    case 'terminal':
      return <TerminalSettings />
    case 'browser':
      return <BrowserSettings />
    case 'providers':
      return <ProvidersSettings />
    case 'extensions':
      return <ExtensionsTab />
    case 'keybindings':
      return <KeybindingsSettings />
    case 'active-sessions':
      return <ActiveSessionsSettings />
    case 'hosts':
      return <HostsSettings />
    case 'devices':
      return <DevicesSettings />
    case 'developer':
      return <DeveloperSettings />
    default:
      return <AppearanceSettings />
  }
}

export default SettingsDialog
