import type { KeymapPresetId } from '@/features/keymaps/types/keymap-preset-id'

export interface KeymapPreset {
  id: KeymapPresetId
  label: string
  populated: boolean
  bindings: Record<string, string>
}
