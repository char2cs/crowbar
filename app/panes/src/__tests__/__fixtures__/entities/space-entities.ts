import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'

export function folderRecord(over: Partial<Folder> & { id: string }): Folder {
  return {
    spaceId: 's1',
    order: 0,
    owner: 'user',
    style: { label: over.id },
    state: { kind: 'ready' },
    rev: 1,
    enabled: true,
    writeDeny: { denied: false },
    ...over,
  }
}

export function threadRecord(over: Partial<Thread> & { thread: string }): Thread {
  return {
    spaceId: 's1',
    order: 0,
    title: over.thread,
    provider: 'claude',
    state: 'ready',
    createdAt: '2026-01-01T00:00:00Z',
    ...over,
  }
}
