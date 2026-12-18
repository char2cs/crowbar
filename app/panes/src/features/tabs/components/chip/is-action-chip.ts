import type { SlotChip } from '@/sdk/slot/composer/slot-chip'

export function isActionChip(chip: SlotChip): chip is SlotChip & { action: string } {
  return !!chip.action
}
