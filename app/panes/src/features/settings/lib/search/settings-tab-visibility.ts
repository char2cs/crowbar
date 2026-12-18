import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'
export function filterSettingsTabsBySearch<T extends { id: SettingsTab }>(
  tabs: T[],
  matchingTabs: Set<SettingsTab> | null | undefined,
): T[] {
  if (!matchingTabs) {
    return tabs
  }

  return tabs.filter((item) => matchingTabs.has(item.id))
}
