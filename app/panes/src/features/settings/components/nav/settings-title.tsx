import { CaretDown } from '@phosphor-icons/react'
import { useState } from 'react'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'
import type { SettingsTabsProps } from '@/features/settings/components/nav/settings-tabs-props'
import { useVisibleSettingsTabs } from '@/features/settings/hooks/field/use-visible-settings-tabs'

export function SettingsTitle({ tabs, activeTab, onTabChange }: SettingsTabsProps) {
  const [open, setOpen] = useState(false)
  const visibleTabs = useVisibleSettingsTabs(tabs)
  const activeTabItem =
    visibleTabs.find((tab) => tab.id === activeTab) ??
    tabs.find((tab) => tab.id === activeTab) ??
    tabs[0]
  const ActiveTabIcon = activeTabItem.icon
  return (
    <>
      <span className="max-[720px]:hidden">Settings</span>
      <DropdownMenu open={open} onOpenChange={setOpen}>
        <DropdownMenuTrigger className="hidden h-7 max-w-48 min-w-0 items-center gap-1.5 rounded-md border border-border/70 bg-card/50 px-2 text-left text-foreground transition-colors hover:bg-muted max-[720px]:inline-flex">
          <ActiveTabIcon className="size-4 shrink-0 text-muted-foreground" weight="duotone" />
          <span className="truncate">{activeTabItem.label}</span>
          <CaretDown className="size-3.5 shrink-0 text-muted-foreground" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="min-w-44">
          {visibleTabs.map((tab) => (
            <TitleMenuItem
              key={tab.id}
              tab={tab}
              isActive={tab.id === activeTab}
              onSelect={() => onTabChange(tab.id)}
            />
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  )
}

interface TitleMenuItemProps {
  tab: SettingsTabsProps['tabs'][number]
  isActive: boolean
  onSelect: () => void
}

function TitleMenuItem({ tab, isActive, onSelect }: TitleMenuItemProps) {
  const Icon = tab.icon
  return (
    <DropdownMenuItem
      onClick={onSelect}
      className={isActive ? 'bg-muted text-foreground' : undefined}
    >
      <Icon className="size-4" weight="duotone" />
      {tab.label}
    </DropdownMenuItem>
  )
}
