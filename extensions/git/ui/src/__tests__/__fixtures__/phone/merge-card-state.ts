import { vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { MergeBox } from '@/changes/merge/card/merge-box'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'

export const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: 2,
  work: 'idle',
  working: null,
  error: null,
}

export function cardState(overrides: Partial<MergeCardState> = {}): MergeCardState {
  return {
    box: BOX,
    message: '',
    skipped: new Set(),
    uncommitted: {
      files: [listed('a.ts'), listed('b.ts')],
      loaded: true,
      complete: true,
      failed: false,
      refresh: vi.fn(),
    },
    ticked: 2,
    notes: [],
    setMessage: vi.fn(),
    togglePath: vi.fn(),
    commit: vi.fn(),
    merge: vi.fn(),
    chooseStrategy: vi.fn(),
    ...overrides,
  }
}
