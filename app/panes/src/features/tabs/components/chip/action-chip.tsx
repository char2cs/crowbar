import {
  GitBranchIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  LockIcon,
  WarningIcon,
  type Icon,
} from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import type { SlotChip } from '@/sdk/slot/slot-chip'
import { renderSegments } from '@/features/tabs/components/chip/chip-segments'

const CHIP_ICONS: Record<string, Icon> = {
  'git-branch': GitBranchIcon,
  'git-merge': GitMergeIcon,
  'git-pull-request': GitPullRequestIcon,
  lock: LockIcon,
  warning: WarningIcon,
}

function chipText(chip: SlotChip): string {
  return chip.segments.map((segment) => segment.text).join('')
}

function ChipIcon({ name }: { name: string | undefined }) {
  const Glyph = name ? CHIP_ICONS[name] : undefined
  return Glyph ? <Glyph className="size-3" /> : null
}

export function ActionChip({
  chip,
  onRun,
}: {
  chip: SlotChip & { action: string }
  onRun: (chip: SlotChip & { action: string }) => void
}) {
  const label = chip.tooltip ?? chipText(chip)
  return (
    <Button
      variant="outline"
      className="chip review"
      aria-label={label}
      tooltip={chip.tooltip}
      tooltipSide="bottom"
      onClick={() => onRun(chip)}
    >
      <ChipIcon name={chip.icon} />
      {renderSegments(chip.segments)}
    </Button>
  )
}
