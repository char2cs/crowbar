export interface Thread {
  thread: string
  folderId?: string
  parentThreadId?: string
  order: number
  spaceId: string
  title: string
  provider: string
  state: 'pending' | 'ready' | 'running' | 'failed'
  liveRunnerId?: string
  createdAt: string
  lastTurn?: { id: string; status: string; text?: string }
  pendingMove?: string
  moveFailed?: string
}
