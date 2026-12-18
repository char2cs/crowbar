import type { MergeWork } from './merge-work'

export interface MergeRun {
  running: MergeWork | null
  conflicts: boolean
  failure: string | null
  noteConflicts(): void
  clearConflicts(): void
  fail(error: unknown): void
  run(work: MergeWork, job: Promise<void>): Promise<void>
}
