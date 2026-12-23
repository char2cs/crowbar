import { Warning } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { formatChord } from '@/features/keymaps/lib/chord'
import { getCommand } from '@/features/keymaps/lib/registry'
import type { Command } from '@/features/keymaps/types/command/command'
import type { EffectiveBinding } from '@/features/keymaps/types/effective-binding'
import { useChordCapture } from '@/features/settings/hooks/field/use-chord-capture'
import { cn } from '@/lib/styling/class-names'

const WARNING_ICON_SIZE = 14

interface RebindControlProps {
  command: Command
  binding: EffectiveBinding
  conflictCommandIds: string[]
  onCapture: (chord: string) => void
}

function ConflictWarning({ labels }: { labels: string }) {
  return (
    <WithTooltip
      content={`Also bound to: ${labels}`}
      trigger={
        <span className="text-destructive flex items-center gap-1">
          <Warning size={WARNING_ICON_SIZE} weight="duotone" />
        </span>
      }
    />
  )
}

export function RebindControl({
  command,
  binding,
  conflictCommandIds,
  onCapture,
}: RebindControlProps) {
  const { capturing, toggleCapturing } = useChordCapture(onCapture)

  const hasConflict = conflictCommandIds.length > 0
  const conflictLabels = conflictCommandIds.map((id) => getCommand(id)?.label ?? id).join(', ')

  return (
    <div className="flex items-center gap-2">
      {hasConflict && <ConflictWarning labels={conflictLabels} />}
      <Button
        type="button"
        variant={capturing ? 'default' : 'outline'}
        compact
        disabled={!command.liveEditable}
        onClick={toggleCapturing}
        className={cn(
          'ui-text-sm min-w-[88px] justify-center font-mono',
          hasConflict && 'border-destructive text-destructive',
        )}
      >
        {capturing ? 'Press keys…' : formatChord(binding.chord) || 'Unbound'}
      </Button>
    </div>
  )
}
