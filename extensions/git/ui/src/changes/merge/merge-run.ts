import type { MergeWork } from './merge-work'

export interface MergeRun {
  running: MergeWork | null
  failure: string | null
  fail(error: unknown): void
  run(work: MergeWork, job: Promise<void>): Promise<void>
}
