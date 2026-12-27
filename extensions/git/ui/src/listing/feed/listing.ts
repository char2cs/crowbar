import type { ListedFile } from '@/listing/listed-file'

export interface Listing {
  files: readonly ListedFile[]
  loaded: boolean
  complete: boolean
  failed: boolean
}
