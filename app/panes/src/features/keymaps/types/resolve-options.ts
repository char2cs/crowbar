import type { Command } from '@/features/keymaps/types/command'
import type { KeymapOverrides } from '@/features/keymaps/types/keymap-overrides'
import type { KeymapPresetId } from '@/features/keymaps/types/keymap-preset-id'

export interface ResolveOptions {
  preset: KeymapPresetId
  overrides: KeymapOverrides
  commands?: Command[]
}
