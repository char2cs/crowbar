import { COMMANDS } from '@/features/keymaps/registry'
import { getPreset } from '@/features/keymaps/defaults/keybinding-presets'
import { normalizeChord } from '@/features/keymaps/lib/chord'
import type { Command } from '@/features/keymaps/types/command/command'
import type { EffectiveBinding } from '@/features/keymaps/types/effective-binding'
import type { ResolveOptions } from '@/features/keymaps/types/resolve-options'

function resolveBinding(command: Command, opts: ResolveOptions): EffectiveBinding {
  const userChord = opts.overrides[command.id]
  if (userChord != null) {
    return { commandId: command.id, chord: normalizeChord(userChord), source: 'user' }
  }
  const presetChord = getPreset(opts.preset).bindings[command.id]
  if (presetChord != null) {
    return { commandId: command.id, chord: normalizeChord(presetChord), source: 'preset' }
  }
  return { commandId: command.id, chord: normalizeChord(command.defaultChord), source: 'default' }
}

export function getEffectiveBindings(opts: ResolveOptions): EffectiveBinding[] {
  const commands = opts.commands ?? COMMANDS
  return commands.map((command) => resolveBinding(command, opts))
}

export function getEffectiveChordMap(opts: ResolveOptions): Record<string, string> {
  return Object.fromEntries(getEffectiveBindings(opts).map((b) => [b.commandId, b.chord]))
}

export function findConflictingCommands(
  commandId: string,
  chord: string,
  opts: ResolveOptions,
): string[] {
  const normalized = normalizeChord(chord)
  if (!normalized) return []
  return getEffectiveBindings(opts).flatMap((b) =>
    b.commandId !== commandId && b.chord === normalized ? [b.commandId] : [],
  )
}
