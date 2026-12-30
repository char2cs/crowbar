import type { AddWish } from './ask/add-wish.js'
import type { ConfirmWish } from './ask/confirm-wish.js'
import type { MenuWish } from './ask/menu-wish.js'
import type { ModelsWish } from './ask/models-wish.js'
import type { NameWish } from './ask/name-wish.js'
import type { PlacesWish } from './ask/places-wish.js'

export type Wish = ModelsWish | AddWish | MenuWish | PlacesWish | NameWish | ConfirmWish
