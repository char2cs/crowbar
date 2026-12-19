import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiFetch = vi.fn()
vi.mock('@/lib/api/fetch', () => ({ apiFetch: (...a: unknown[]) => apiFetch(...a) }))

<<<<<<< HEAD:app/panes/src/__tests__/features/agent/api/chat-rows-reads.test.ts
import { readOlderRows, readRow } from '@/features/agent/api/feed/chat-rows-reads'
import { PAGE_BYTES } from '@/features/agent/lib/turn/feed-window'
import { qualify } from '@/lib/host/host-path'
=======
import { readOlderRows, readRow } from '@/features/agent/api/feed/chat-rows-reads'
import { PAGE_BYTES } from '@/features/agent/lib/turn/feed-window'
import { qualify } from '@/lib/host/host-path'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/api/feed/chat-rows-reads.test.ts
import { chatEntity, putEntities, resetEntities } from '@/__tests__/__fixtures__/sidebar-entities'

beforeEach(() => {
  apiFetch.mockReset()
  resetEntities()
  putEntities('chat', [chatEntity({ id: 'chat/1', projectId: 'p2' })], 'host-2')
  putEntities('chat', [chatEntity({ id: 'c1', projectId: 'p1' })])
})

describe('chat rows reads', () => {
  it('asks the chat’s own host for the rows before a seq, by wire size', async () => {
    apiFetch.mockResolvedValue({ rows: [], from: 0, more: false })
    await readOlderRows('host-2', 'chat/1', 40)
    expect(apiFetch).toHaveBeenCalledWith(
      `${qualify('host-2', '/v1/spaces/p2/threads/chat%2F1')}/rows?before=40&bytes=${PAGE_BYTES}`,
    )
  })

  it('reads one row whole', async () => {
    const row = { seq: 7 }
    apiFetch.mockResolvedValue(row)
    await expect(readRow('local', 'c1', 7)).resolves.toBe(row)
    expect(apiFetch).toHaveBeenCalledWith(`${qualify('local', '/v1/spaces/p1/threads/c1')}/rows/7`)
  })
})
