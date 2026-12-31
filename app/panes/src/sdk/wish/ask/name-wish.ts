import type { WishEntry } from '../part/wish-entry.js'

export interface NameWish {
  kind: 'name'
  title: string
  message?: string
  placeholder?: string
  text: string
  accept: WishEntry
  cancel: WishEntry
}
