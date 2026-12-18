import { MagnifyingGlass } from '@phosphor-icons/react'
import { Button } from '@/review/control/basic/button'
import type { DiffLayout } from './diff-layout'
import { DiffLayoutToggle } from './diff-layout-toggle'

interface DiffTabControlsProps {
  diffStyle: DiffLayout
  searchOpen: boolean
  onDiffStyleChange(next: DiffLayout): void
  onToggleSearch(): void
}

export function DiffTabControls({
  diffStyle,
  searchOpen,
  onDiffStyleChange,
  onToggleSearch,
}: DiffTabControlsProps) {
  return (
    <div className="rv-inline-row">
      <DiffLayoutToggle value={diffStyle} onChange={onDiffStyleChange} />
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="Find in diff"
        aria-pressed={searchOpen}
        tooltip="Find in diff"
        onClick={onToggleSearch}
      >
        <MagnifyingGlass />
      </Button>
    </div>
  )
}
