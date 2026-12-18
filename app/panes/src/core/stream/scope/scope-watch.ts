import type { Problem } from '@/lib/errors/problem/problem'

export interface ScopeWatch {
  synced?(): void
  refused?(problem: Problem | undefined): void
  failed?(times: number): void
}
