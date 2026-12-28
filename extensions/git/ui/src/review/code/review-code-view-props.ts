import type { Ref } from 'react'
import type { ListedFile } from '@/listing/listed-file'
import type { ScrollMemory } from '@/review/scroll/scroll-memory'
import type { ReviewCodeViewHandle } from './review-code-view-handle'

export interface ReviewCodeViewProps {
  wsId: string
  files: readonly ListedFile[]
  complete: boolean
  scrollMemory: ScrollMemory
  commit?: string
  isActivePane?: boolean
  diffStyle?: 'split' | 'unified'
  surfaceRef?: Ref<ReviewCodeViewHandle>
}
