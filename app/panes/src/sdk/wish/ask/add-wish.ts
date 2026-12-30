import type { WishEntry } from '../part/wish-entry.js'
import type { WishSource } from '../part/file/wish-source.js'
import type { WishStagedFile } from '../part/file/wish-staged-file.js'

export interface AddWish {
  kind: 'add'
  title: string
  note?: string
  sources: WishSource[]
  files: WishStagedFile[]
  hint?: string
  attach: WishEntry
}
