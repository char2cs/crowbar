import type { WishChoice } from './wish-choice.js'
import type { WishIcon } from './wish-icon.js'

export interface WishProvider {
  id: string
  title: string
  icon?: WishIcon
  models: WishChoice[]
}
