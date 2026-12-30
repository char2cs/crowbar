import type { DeviceTrait } from './device-trait.js'
import type { SafeArea } from './safe-area.js'

export interface Surroundings {
  safeArea: SafeArea
  traits: DeviceTrait[]
}
