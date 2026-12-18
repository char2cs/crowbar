import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'

export interface KeymapPreset {
  id: KeymapPresetId
  label: string
  populated: boolean
  bindings: Record<string, string>
}
