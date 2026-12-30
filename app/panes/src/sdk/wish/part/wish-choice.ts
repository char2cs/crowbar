import type { WishIcon } from './wish-icon.js'

export interface WishChoice {
  id: string
  title: string
  detail?: string
  icon?: WishIcon
}
