import type { WishEntry } from './wish-entry.js'

export interface WishGroup {
  title?: string
  entries: WishEntry[]
}
