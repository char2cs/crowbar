import type { WishGroup } from '../part/wish-group.js'

export interface MenuWish {
  kind: 'menu'
  anchor: { x: number; y: number; width: number; height: number }
  groups: WishGroup[]
}
