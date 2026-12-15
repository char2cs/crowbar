import {
  GitBranchIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  LockIcon,
  WarningIcon,
  type Icon,
} from '@phosphor-icons/react'
import { Button } from '@/components/ui/button'
import type { SlotChip } from '@/sdk/slot-chip'
import type { SlotSegment } from '@/sdk/slot-segment'
import type { SlotTone } from '@/sdk/slot-tone'
import { cn } from '@/lib/utils'

const CHIP_ICONS: Record<string, Icon> = {
  'git-branch': GitBranchIcon,
  'git-merge': GitMergeIcon,
  'git-pull-request': GitPullRequestIcon,
  lock: LockIcon,
  warning: WarningIcon,
}

const TONE_CLASS: Record<SlotTone, string> = {
  neutral: '',
  muted: 'text-muted-foreground',
  positive: 'added',
  negative: 'deleted',
  warning: 'text-amber-500',
  accent: 'text-primary',
}

export function isActionChip(chip: SlotChip): chip is SlotChip & { action: string } {
  return !!chip.action
}

function chipText(chip: SlotChip): string {
  return chip.segments.map((segment) => segment.text).join('')
}

function Segments({ segments }: { segments: SlotSegment[] }) {
  let offset = 0
  return segments.map((segment) => {
    const at = offset
    offset += segment.text.length
    return (
      <span key={at} className={cn(TONE_CLASS[segment.tone], segment.mono && 'font-mono')}>
        {segment.text}
      </span>
    )
  })
}

function ChipIcon({ name }: { name: string | undefined }) {
  const Glyph = name ? CHIP_ICONS[name] : undefined
  return Glyph ? <Glyph className="size-3" /> : null
}

export function ChipRoute({ chip }: { chip: SlotChip }) {
  return (
    <span data-testid="chat-branch-header-route" className="min-w-0 truncate">
      <Segments segments={chip.segments} />
    </span>
  )
}

export function ActionChip({
  chip,
  onRun,
}: {
  chip: SlotChip & { action: string }
  onRun: (action: string) => void
}) {
  const label = chip.tooltip ?? chipText(chip)
  return (
    <Button
      variant="outline"
      className="chip review"
      aria-label={label}
      tooltip={chip.tooltip}
      tooltipSide="bottom"
      onClick={() => onRun(chip.action)}
    >
      <ChipIcon name={chip.icon} />
      <Segments segments={chip.segments} />
    </Button>
  )
}
