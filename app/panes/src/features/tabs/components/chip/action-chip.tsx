import { NAMED_ICONS } from '@/components/ui/decoration/named-icons'
import { Button } from '@/components/ui/button/button'
import type { SlotChip } from '@/sdk/slot/slot-chip'
import { renderSegments } from '@/features/tabs/components/chip/chip-segments'

function chipText(chip: SlotChip): string {
  return chip.segments.map((segment) => segment.text).join('')
}

function ChipIcon({ name }: { name: string | undefined }) {
  const Glyph = name ? NAMED_ICONS[name] : undefined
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
      variant="ghost"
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
