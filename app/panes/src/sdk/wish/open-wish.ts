import type { Wish } from './wish.js'

export interface OpenWish {
  change(wish: Wish): void
  close(): void
}
