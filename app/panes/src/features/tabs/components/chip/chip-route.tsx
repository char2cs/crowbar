import { renderSegments } from '@/features/tabs/components/chip/chip-segments'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'

export function ChipRoute({ chip }: { chip: SlotChip }) {
  return (
    <span data-testid="chat-thread-header-route" className="min-w-0 truncate">
      {renderSegments(chip.segments)}
    </span>
  )
}
