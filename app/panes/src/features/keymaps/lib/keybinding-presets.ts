import { TAB_REOPEN_CLOSED } from '@/features/keymaps/lib/registry'
import type { KeymapPreset } from '@/features/keymaps/types/preset/keymap-preset'
import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'

export const DEFAULT_PRESET_ID: KeymapPresetId = 'default'
const COMPACT_PRESET_ID: KeymapPresetId = 'compact'

const KEYMAP_PRESETS: Record<KeymapPresetId, KeymapPreset> = {
  default: {
    id: DEFAULT_PRESET_ID,
    label: 'Default',
    populated: true,
    bindings: {},
  },
  compact: {
    id: COMPACT_PRESET_ID,
    label: 'Compact',
    populated: true,
    bindings: {
      [TAB_REOPEN_CLOSED]: 'mod+shift+r',
    },
  },
}

export const KEYMAP_PRESET_OPTIONS: Array<{ value: KeymapPresetId; label: string }> = [
  { value: DEFAULT_PRESET_ID, label: 'Default' },
  { value: COMPACT_PRESET_ID, label: 'Compact (alternate)' },
]

export function getPreset(id: KeymapPresetId): KeymapPreset {
  return KEYMAP_PRESETS[id] ?? KEYMAP_PRESETS.default
}

export function isKeymapPresetId(value: unknown): value is KeymapPresetId {
  return value === DEFAULT_PRESET_ID || value === COMPACT_PRESET_ID
}
