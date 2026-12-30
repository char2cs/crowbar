import type { WishIcon } from '../wish-icon.js'

export interface WishSource {
  id: string
  title: string
  icon?: WishIcon
  opens: 'camera' | 'photos' | 'files' | 'nothing'
}
