import type { Ref } from 'react'
import type { FileOutline } from '@/review/file/file-outline'
import type { GitDiff } from '@/review/file/git-diff'
import type { ReviewCodeViewHandle } from './review-code-view-handle'
import type { ScrollMemory } from '@/review/scroll/scroll-memory'

export interface ReviewCodeViewProps {
  wsId: string
  files: readonly GitDiff[]
  outline: readonly FileOutline[]
  scrollMemory: ScrollMemory
  commit?: string
  isActivePane?: boolean
  diffStyle?: 'split' | 'unified'
  surfaceRef?: Ref<ReviewCodeViewHandle>
}
