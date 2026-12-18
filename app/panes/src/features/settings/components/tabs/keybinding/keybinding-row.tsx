import { Keyboard } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import type { Command } from '@/features/keymaps/types/command/command'
import type { EffectiveBinding } from '@/features/keymaps/types/effective-binding'
import { RebindControl } from '@/features/settings/components/tabs/keybinding/rebind-control'

const ICON_SIZE = 14

interface KeybindingRowProps {
  command: Command
  binding: EffectiveBinding | undefined
  conflictCommandIds: string[]
  isOverridden: boolean
  onCapture: (chord: string) => void
  onReset: () => void
}

function BindingBadges({ command, binding }: { command: Command; binding: EffectiveBinding }) {
  return (
    <>
      {!command.liveEditable && (
        <span className="ui-text-xs rounded bg-muted px-1.5 py-0.5 text-muted-foreground">
          display-only
        </span>
      )}
      {binding.source !== 'default' && (
        <span className="ui-text-xs text-accent-foreground">
          {binding.source === 'user' ? 'custom' : 'preset'}
        </span>
      )}
    </>
  )
}

export function KeybindingRow({
  command,
  binding,
  conflictCommandIds,
  isOverridden,
  onCapture,
  onReset,
}: KeybindingRowProps) {
  if (!binding) return null
  return (
    <div className="flex items-center justify-between gap-3 px-1 py-2">
      <div className="min-w-0">
        <div className="ui-font ui-text-sm flex items-center gap-2 text-foreground">
          <Keyboard size={ICON_SIZE} className="shrink-0 text-muted-foreground" />
          <span className="truncate">{command.label}</span>
          <BindingBadges command={command} binding={binding} />
        </div>
      </div>
      <div className="flex items-center gap-2">
        <RebindControl
          command={command}
          binding={binding}
          conflictCommandIds={conflictCommandIds}
          onCapture={onCapture}
        />
        {isOverridden && (
          <Button
            type="button"
            variant="ghost"
            compact
            className="ui-text-xs text-muted-foreground"
            onClick={onReset}
          >
            Reset
          </Button>
        )}
      </div>
    </div>
  )
}
