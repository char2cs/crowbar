import type { WishFileState } from './wish-file-state.js'

export interface WishStagedFile {
  id: string
  name: string
  detail?: string
  state: WishFileState
}
