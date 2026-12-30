import type { Wish } from './wish.js'

export type WishFrame =
  | { kind: 'sheet.show'; id: number; wish: Wish }
  | { kind: 'sheet.change'; id: number; wish: Wish }
  | { kind: 'sheet.close'; id: number }
