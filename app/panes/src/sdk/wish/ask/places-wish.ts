import type { WishChoice } from '../part/wish-choice.js'

export interface PlacesWish {
  kind: 'places'
  title: string
  places: WishChoice[]
  chosen?: string
}
