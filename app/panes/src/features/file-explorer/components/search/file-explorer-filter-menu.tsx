import type React from 'react'
import { Check, Eye, Funnel, EyeSlash } from '@phosphor-icons/react'
import { useMemo, useRef, useState } from 'react'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { Settings } from '@/features/settings/types/settings'
import { Button } from '@/components/ui/button/button'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'
import { cn } from '@/lib/styling/class-names'

type FilterSetting = keyof Pick<
  Settings,
  'showHiddenFilesInFileTree' | 'showGitignoredFilesInFileTree'
>

const FILTER_ENTRIES: {
  id: string
  label: string
  icon: React.ReactNode
  setting: FilterSetting
}[] = [
  {
    id: 'hidden-files',
    label: 'Hidden Files',
    icon: <Eye />,
    setting: 'showHiddenFilesInFileTree',
  },
  {
    id: 'gitignored-files',
    label: 'Gitignored Files',
    icon: <EyeSlash />,
    setting: 'showGitignoredFilesInFileTree',
  },
]

const BUTTON_CLASS = cn(
  'h-7.5 w-7.5 shrink-0 self-stretch rounded-lg p-0 sm:h-6.5 sm:w-6.5',
  'hover:bg-[color-mix(in_oklch,var(--popover),var(--foreground)_10%)] dark:hover:bg-[color-mix(in_oklch,var(--popover),var(--foreground)_10%)]',
  'data-pressed:bg-[color-mix(in_oklch,var(--popover),var(--foreground)_16%)] dark:data-pressed:bg-[color-mix(in_oklch,var(--popover),var(--foreground)_16%)]',
)
const BUTTON_ACTIVE_CLASS = cn(BUTTON_CLASS, 'text-secondary')

function buildMenuItems(
  shown: Record<FilterSetting, boolean>,
  toggle: (setting: FilterSetting) => void,
): MenuItem[] {
  return FILTER_ENTRIES.map(({ id, label, icon, setting }) => ({
    id,
    label,
    icon,
    keybinding: shown[setting] ? <Check className="size-3.5 text-primary" /> : null,
    onClick: () => toggle(setting),
  }))
}

function useFilterMenuItems(): MenuItem[] {
  const showHidden = useSettingsStore((s) => s.settings.showHiddenFilesInFileTree)
  const showGitignored = useSettingsStore((s) => s.settings.showGitignoredFilesInFileTree)
  const updateSetting = useSettingsStore((s) => s.updateSetting)
  const shown = useMemo(
    () => ({
      showHiddenFilesInFileTree: showHidden,
      showGitignoredFilesInFileTree: showGitignored,
    }),
    [showHidden, showGitignored],
  )
  return useMemo(
    () => buildMenuItems(shown, (setting) => void updateSetting(setting, !shown[setting])),
    [shown, updateSetting],
  )
}

export function FileExplorerFilterMenu() {
  const hasActiveFilters = useSettingsStore(
    (s) => !s.settings.showHiddenFilesInFileTree || !s.settings.showGitignoredFilesInFileTree,
  )
  const menuItems = useFilterMenuItems()
  const [isMenuOpen, setMenuOpen] = useState(false)
  const filterButtonRef = useRef<HTMLButtonElement>(null)

  return (
    <>
      <Button
        ref={filterButtonRef}
        variant="outline"
        active={hasActiveFilters}
        tooltip="Filter Files"
        tooltipSide="bottom"
        className={hasActiveFilters ? BUTTON_ACTIVE_CLASS : BUTTON_CLASS}
        onClick={() => setMenuOpen(true)}
      >
        <Funnel className="size-3.5" />
      </Button>
      <Dropdown
        isOpen={isMenuOpen}
        anchorRef={filterButtonRef}
        anchorSide="bottom"
        anchorAlign="end"
        items={menuItems}
        onClose={() => setMenuOpen(false)}
        closeOnSelect={false}
        className="w-fit min-w-fit"
      />
    </>
  )
}
