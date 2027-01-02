import { MagnifyingGlass } from '@phosphor-icons/react'
import { Button } from '@/review/control/button'
import type { DiffLayout } from './diff-layout'
import { DiffLayoutToggle } from './diff-layout-toggle'

interface DiffTabControlsProps {
  choice?: DiffLayout
  searchOpen: boolean
  onDiffStyleChange(next: DiffLayout): void
  onToggleSearch(): void
}

export function DiffTabControls({
  choice,
  searchOpen,
  onDiffStyleChange,
  onToggleSearch,
}: DiffTabControlsProps) {
  return (
    <div className="rv-inline-row">
      {choice && <DiffLayoutToggle value={choice} onChange={onDiffStyleChange} />}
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
