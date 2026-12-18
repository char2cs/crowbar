import type { Command } from '@/features/keymaps/types/command/command'
import type { KeymapOverrides } from '@/features/keymaps/types/preset/keymap-overrides'
import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'

export interface ResolveOptions {
  preset: KeymapPresetId
  overrides: KeymapOverrides
  commands?: Command[]
}
