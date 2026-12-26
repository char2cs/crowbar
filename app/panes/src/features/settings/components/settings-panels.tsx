import type { ReactNode } from 'react'
import type { SettingsTabsProps } from '@/features/settings/components/nav/settings-tabs-props'
import { SettingsVerticalTabs } from '@/features/settings/components/nav/settings-vertical-tabs'

interface SettingsPanelsProps extends SettingsTabsProps {
  children: ReactNode
}

export function SettingsPanels({ tabs, activeTab, onTabChange, children }: SettingsPanelsProps) {
  return (
    <div className="flex h-full w-full min-w-0 overflow-hidden">
      <div className="w-52 shrink-0 max-[720px]:hidden">
        <SettingsVerticalTabs
          tabs={tabs}
          activeTab={activeTab}
          onTabChange={onTabChange}
          panelIdForTab={(tab) => `settings-panel-${tab}`}
        />
      </div>
      <div
        id={`settings-panel-${activeTab}`}
        role="tabpanel"
        aria-labelledby={`settings-tab-${activeTab}`}
        data-settings-content=""
        tabIndex={-1}
        className="min-w-0 flex-1 overflow-y-auto p-3 [--app-ui-control-font-size:var(--ui-text-sm)] max-[720px]:p-2"
      >
        {children}
      </div>
    </div>
  )
}
