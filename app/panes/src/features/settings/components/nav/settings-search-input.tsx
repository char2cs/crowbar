import { MagnifyingGlass as Search } from '@phosphor-icons/react'
import { Input } from '@/components/ui/input/input'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

interface SettingsSearchInputProps {
  className?: string
}

export function SettingsSearchInput({ className }: SettingsSearchInputProps) {
  const searchQuery = useSettingsStore((state) => state.search.query)
  const setSearchQuery = useSettingsStore((state) => state.setSearchQuery)
  return (
    <Input
      type="text"
      id="settings-search"
      name="settings-search"
      placeholder="Search settings..."
      value={searchQuery}
      onChange={(e) => setSearchQuery(e.target.value)}
      leftIcon={Search}
      size="sm"
      className={className}
    />
  )
}
