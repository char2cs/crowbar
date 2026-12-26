import * as React from 'react'
import { useVisibleSettingsTabs } from '@/features/settings/hooks/use-visible-settings-tabs'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { SettingsTabsProps } from '@/features/settings/components/nav/settings-tabs-props'
import type { SettingsTab } from '@/features/window/stores/settings-tab'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

interface SettingsVerticalTabsProps extends SettingsTabsProps {
  panelIdForTab?: (tab: SettingsTab) => string
}

interface SettingsTabButtonProps {
  item: SettingsTabItem
  isActive: boolean
  panelId: string
  buttonRef: (element: HTMLButtonElement | null) => void
  onSelect: () => void
  onKeyDown: (event: React.KeyboardEvent) => void
}

const NAVIGATION_TARGETS: Partial<Record<string, (index: number, count: number) => number>> = {
  ArrowDown: (index, count) => (index + 1) % count,
  ArrowRight: (index, count) => (index + 1) % count,
  ArrowUp: (index, count) => (index - 1 + count) % count,
  ArrowLeft: (index, count) => (index - 1 + count) % count,
  Home: () => 0,
  End: (_index, count) => count - 1,
}

function scrollSidebarByWheel(container: HTMLDivElement | null, event: React.WheelEvent) {
  if (!container) return

  const canScroll = container.scrollHeight > container.clientHeight
  if (!canScroll || event.deltaY === 0) return

  container.scrollTop += event.deltaY
  event.preventDefault()
}

function useActiveTabFollowsSearch(
  visibleTabs: SettingsTabItem[],
  activeTab: SettingsTab,
  onTabChange: (tab: SettingsTab) => void,
) {
  const searchQuery = useSettingsStore((state) => state.search.query)

  React.useEffect(() => {
    const firstVisibleTab = visibleTabs[0]?.id
    if (!searchQuery || !firstVisibleTab) return
    if (firstVisibleTab !== activeTab) onTabChange(firstVisibleTab)
  }, [searchQuery, visibleTabs, activeTab, onTabChange])
}

function SettingsTabButton({
  item,
  isActive,
  panelId,
  buttonRef,
  onSelect,
  onKeyDown,
}: SettingsTabButtonProps) {
  const Icon = item.icon
  return (
    <Button
      ref={buttonRef}
      type="button"
      variant="ghost"
      compact
      onClick={onSelect}
      onKeyDown={onKeyDown}
      role="tab"
      id={`settings-tab-${item.id}`}
      aria-selected={isActive}
      aria-controls={panelId}
      tabIndex={isActive ? 0 : -1}
      className={cn(
        'ui-text-sm h-auto w-full justify-start gap-2.5 rounded-xl px-2.5 py-1.5 text-left',
        isActive
          ? 'bg-primary/12 text-foreground'
          : 'text-muted-foreground hover:bg-accent hover:text-foreground',
      )}
    >
      <Icon className="size-[18px] shrink-0 text-current" weight="duotone" />
      <span className="font-heading truncate text-[length:calc(19px*var(--app-ui-scale))]">
        {item.label}
      </span>
    </Button>
  )
}

function useTabNavigation(visibleTabs: SettingsTabItem[], onTabChange: (tab: SettingsTab) => void) {
  const tabRefs = React.useRef<Array<HTMLButtonElement | null>>([])

  const focusTabAtIndex = React.useCallback(
    (index: number) => {
      const nextTab = visibleTabs[index]
      if (!nextTab) return

      onTabChange(nextTab.id)
      window.requestAnimationFrame(() => tabRefs.current[index]?.focus())
    },
    [onTabChange, visibleTabs],
  )

  const setTabRef = (index: number) => (element: HTMLButtonElement | null) => {
    tabRefs.current[index] = element
  }

  const handleKeyDown = (index: number) => (event: React.KeyboardEvent) => {
    const target = NAVIGATION_TARGETS[event.key]
    if (!target) return
    event.preventDefault()
    focusTabAtIndex(target(index, visibleTabs.length))
  }

  return { setTabRef, handleKeyDown }
}

export const SettingsVerticalTabs = ({
  tabs,
  activeTab,
  onTabChange,
  panelIdForTab = (tab) => `settings-panel-${tab}`,
}: SettingsVerticalTabsProps) => {
  const scrollContainerRef = React.useRef<HTMLDivElement>(null)
  const visibleTabs = useVisibleSettingsTabs(tabs)

  useActiveTabFollowsSearch(visibleTabs, activeTab, onTabChange)
  const { setTabRef, handleKeyDown } = useTabNavigation(visibleTabs, onTabChange)

  return (
    <div className="flex h-full flex-col">
      <div
        ref={scrollContainerRef}
        role="tablist"
        aria-orientation="vertical"
        aria-label="Settings sections"
        className="flex-1 space-y-0.5 overflow-hidden p-2"
        onWheelCapture={(event) => scrollSidebarByWheel(scrollContainerRef.current, event)}
      >
        {visibleTabs.map((item, index) => (
          <SettingsTabButton
            key={item.id}
            item={item}
            isActive={activeTab === item.id}
            panelId={panelIdForTab(item.id)}
            buttonRef={setTabRef(index)}
            onSelect={() => onTabChange(item.id)}
            onKeyDown={handleKeyDown(index)}
          />
        ))}
        {visibleTabs.length === 0 && (
          <div className="ui-font ui-text-sm p-2 text-center text-muted-foreground">
            No matching settings
          </div>
        )}
      </div>
    </div>
  )
}
