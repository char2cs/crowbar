import type { ReaderIntent } from '@/features/agent/hooks/reader-intent'

export interface TranscriptAnchor {
  scrollRef: React.RefObject<HTMLDivElement | null>
  intent: ReaderIntent
  onScroll(): void
  afterMeasuredCommit(): void
  afterSettledCommit(): void
  notifyReflow(): void
  noteScrollWrite(): void
  stick(): void
  keepPlace(): void
  holdsBottom(): boolean
  awayFromEnd(): boolean
  subscribe(listener: VoidFunction): VoidFunction
}
