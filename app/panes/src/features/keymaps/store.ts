import { create } from 'zustand'
import { createSelectors } from '@/lib/store/zustand-selectors'
import { normalizeChord } from '@/features/keymaps/lib/chord'
import {
  OVERRIDES_KEY,
  PRESET_KEY,
  isChordMap,
  persist,
  readOverrides,
  readPreset,
} from '@/features/keymaps/lib/keymap-storage'
import type { KeymapOverrides } from '@/features/keymaps/types/preset/keymap-overrides'
import type { KeymapPresetId } from '@/features/keymaps/types/preset/keymap-preset-id'

interface KeymapStoreState {
  preset: KeymapPresetId
  overrides: KeymapOverrides
  actions: {
    setPreset: (preset: KeymapPresetId) => void
    setOverride: (commandId: string, chord: string) => void
    clearOverride: (commandId: string) => void
    adoptShellOverrides: (overrides: unknown) => void
    resetOverrides: () => void
  }
}

type StoreSet = (
  partial: Partial<KeymapStoreState> | ((state: KeymapStoreState) => Partial<KeymapStoreState>),
) => void

function withoutOverride(overrides: KeymapOverrides, commandId: string): KeymapOverrides {
  return Object.fromEntries(Object.entries(overrides).filter(([id]) => id !== commandId))
}

function persistOverrides(overrides: KeymapOverrides): Pick<KeymapStoreState, 'overrides'> {
  persist(OVERRIDES_KEY, overrides)
  return { overrides }
}

function withOverride(state: KeymapStoreState, commandId: string, chord: string) {
  return persistOverrides({ ...state.overrides, [commandId]: normalizeChord(chord) })
}

function clearedOverride(state: KeymapStoreState, commandId: string) {
  if (!(commandId in state.overrides)) return state
  return persistOverrides(withoutOverride(state.overrides, commandId))
}

function applyPreset(set: StoreSet, preset: KeymapPresetId): void {
  persist(PRESET_KEY, preset)
  set({ preset })
}

function createActions(set: StoreSet): KeymapStoreState['actions'] {
  return {
    setPreset: (preset) => applyPreset(set, preset),
    setOverride: (commandId, chord) => set((state) => withOverride(state, commandId, chord)),
    clearOverride: (commandId) => set((state) => clearedOverride(state, commandId)),
    adoptShellOverrides: (overrides) => set({ overrides: isChordMap(overrides) ? overrides : {} }),
    resetOverrides: () => set(persistOverrides({})),
  }
}

const useKeymapStoreBase = create<KeymapStoreState>((set) => ({
  preset: readPreset(),
  overrides: readOverrides(),
  actions: createActions(set),
}))

export const useKeymapStore = createSelectors(useKeymapStoreBase)
