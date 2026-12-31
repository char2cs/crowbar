import { create } from 'zustand'
import type { DeviceTrait } from '@/sdk/around/device-trait'

export const useDeviceTraits = create<{ traits: DeviceTrait[] }>()(() => ({ traits: [] }))

export function hasDeviceTrait(trait: DeviceTrait): boolean {
  return useDeviceTraits.getState().traits.includes(trait)
}
