import type { WishChoice } from '../part/wish-choice.js'
import type { WishProvider } from '../part/wish-provider.js'

export interface ModelsWish {
  kind: 'models'
  title: string
  providers: WishProvider[]
  provider?: string
  model?: string
  efforts: WishChoice[]
  effort?: string
  permissions: WishChoice[]
  permission?: string
}
