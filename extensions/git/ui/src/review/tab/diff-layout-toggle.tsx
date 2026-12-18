import { Columns, Rows } from '@phosphor-icons/react'
import { Button } from '@/review/control/basic/button'
import type { DiffLayout } from './diff-layout'

const SPLIT: DiffLayout = 'split'
const UNIFIED: DiffLayout = 'unified'

interface DiffLayoutToggleProps {
  value: DiffLayout
  onChange(next: DiffLayout): void
}

export function DiffLayoutToggle({ value, onChange }: DiffLayoutToggleProps) {
  return (
    <div role="group" aria-label="Diff layout" className="rv-toggle-group">
      <Button
        size="icon-sm"
        variant={value === SPLIT ? 'secondary' : 'ghost'}
        aria-pressed={value === SPLIT}
        aria-label="Side-by-side diff"
        tooltip="Side-by-side"
        onClick={() => onChange(SPLIT)}
      >
        <Columns />
      </Button>
      <Button
        size="icon-sm"
        variant={value === UNIFIED ? 'secondary' : 'ghost'}
        aria-pressed={value === UNIFIED}
        aria-label="Inline diff"
        tooltip="Inline"
        onClick={() => onChange(UNIFIED)}
      >
        <Rows />
      </Button>
    </div>
  )
}
