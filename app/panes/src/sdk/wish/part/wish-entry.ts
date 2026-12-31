import type { WishIcon } from './wish-icon.js'

export interface WishEntry {
  id: string
  title: string
  detail?: string
  icon?: WishIcon
  role: 'plain' | 'main' | 'cancel' | 'dangerous'
  enabled: boolean
}
