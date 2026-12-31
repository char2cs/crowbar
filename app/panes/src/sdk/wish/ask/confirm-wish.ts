import type { WishEntry } from '../part/wish-entry.js'

export interface ConfirmWish {
  kind: 'confirm'
  title: string
  message?: string
  accept: WishEntry
  cancel: WishEntry
}
