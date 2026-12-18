import type { GhostRows } from '@/components/layout/drag-ghost/ghost-rows'
import type { GrabOffset } from '@/components/layout/drag-ghost/grab-offset'

export interface StripDrag {
  inBand(x: number, y: number): boolean
  grab: GrabOffset
  position(x: number, y: number): { x: number; y: number }
  ghostRows(): GhostRows
  move(x: number, y: number, ghost: HTMLElement | null): void
  drop(x: number): { el: HTMLElement; mode: 'before' | 'after' } | null
  settle(x: number): void
  dispose(): void
}
