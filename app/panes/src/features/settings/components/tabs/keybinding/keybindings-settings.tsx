import { useCallback, useMemo } from 'react'
import { KEYMAP_PRESET_OPTIONS } from '@/features/keymaps/defaults/keybinding-presets'
import { useKeymapStore } from '@/features/keymaps/stores/store'
import { COMMANDS, CATEGORY_ORDER } from '@/features/keymaps/registry'
import {
  findConflictingCommands,
  getEffectiveBindings,
} from '@/features/keymaps/lib/effective-keymaps'
import type { Command } from '@/features/keymaps/types/command/command'
import type { EffectiveBinding } from '@/features/keymaps/types/effective-binding'
import type { KeymapOverrides } from '@/features/keymaps/types/preset/keymap-overrides'
import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'
import { Button } from '@/components/ui/button/button'
import Section from '@/features/settings/components/row/settings-section'
import { SettingSelect } from '@/features/settings/components/row/setting-select'
import { KeybindingRow } from '@/features/settings/components/tabs/keybinding/keybinding-row'

const COMMAND_GROUPS = CATEGORY_ORDER.flatMap((category) => {
  const commands = COMMANDS.filter((command) => command.category === category)
  return commands.length > 0 ? [{ category, commands }] : []
})

function PresetSection() {
  const preset = useKeymapStore.use.preset()
  const { setPreset } = useKeymapStore.use.actions()
  const selectPreset = (value: string | null) => {
    if (value) setPreset(value as KeymapPresetId)
  }
  return (
    <Section
      title="Preset"
      description="Choose a base keybinding set. Switching presets re-resolves every command's live shortcut. Per-command overrides below take precedence over the preset."
    >
      <div className="flex items-center justify-between px-1 py-1">
        <div className="ui-font ui-text-sm text-muted-foreground">Active preset</div>
        <SettingSelect
          options={KEYMAP_PRESET_OPTIONS}
          value={preset}
          width="xwide"
          onValueChange={selectPreset}
        />
      </div>
      <p className="ui-font ui-text-sm px-1 text-muted-foreground">
        Note: the standard IDE presets (VS Code, JetBrains, Sublime, Xcode, Atom, Emacs, Zed) are
        not yet provided — only Default and one alternate (Compact) ship real bindings.
      </p>
    </Section>
  )
}

interface CategorySectionProps {
  category: string
  commands: Command[]
  bindingByCommand: Map<string, EffectiveBinding>
  overrides: KeymapOverrides
  conflictsFor: (commandId: string) => string[]
}

function CategorySection({
  category,
  commands,
  bindingByCommand,
  overrides,
  conflictsFor,
}: CategorySectionProps) {
  const { setOverride, clearOverride } = useKeymapStore.use.actions()
  return (
    <Section title={category}>
      <div className="divide-y divide-border/60">
        {commands.map((command) => (
          <KeybindingRow
            key={command.id}
            command={command}
            binding={bindingByCommand.get(command.id)}
            conflictCommandIds={conflictsFor(command.id)}
            isOverridden={command.id in overrides}
            onCapture={(chord) => setOverride(command.id, chord)}
            onReset={() => clearOverride(command.id)}
          />
        ))}
      </div>
    </Section>
  )
}

function useKeybindings() {
  const preset = useKeymapStore.use.preset()
  const overrides = useKeymapStore.use.overrides()

  const bindings = useMemo(() => getEffectiveBindings({ preset, overrides }), [preset, overrides])
  const bindingByCommand = useMemo(
    () => new Map(bindings.map((binding) => [binding.commandId, binding])),
    [bindings],
  )

  const conflictsFor = useCallback(
    (commandId: string): string[] => {
      const binding = bindingByCommand.get(commandId)
      if (!binding) return []
      return findConflictingCommands(commandId, binding.chord, { preset, overrides })
    },
    [bindingByCommand, preset, overrides],
  )

  return { overrides, bindingByCommand, conflictsFor }
}

export const KeybindingsSettings = () => {
  const { resetOverrides } = useKeymapStore.use.actions()
  const { overrides, bindingByCommand, conflictsFor } = useKeybindings()

  return (
    <div className="space-y-4">
      <PresetSection />

      {COMMAND_GROUPS.map(({ category, commands }) => (
        <CategorySection
          key={category}
          category={category}
          commands={commands}
          bindingByCommand={bindingByCommand}
          overrides={overrides}
          conflictsFor={conflictsFor}
        />
      ))}

      {Object.keys(overrides).length > 0 && (
        <div className="px-1">
          <Button type="button" variant="outline" compact onClick={() => resetOverrides()}>
            Reset all custom keybindings
          </Button>
        </div>
      )}
    </div>
  )
}
