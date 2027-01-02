import type { WishChoice } from '../part/wish-choice.js'
import type { WishNote } from '../part/wish-note.js'

export interface PlacesWish {
  kind: 'places'
  title: string
  places: WishChoice[]
  chosen?: string
  note?: WishNote
}
