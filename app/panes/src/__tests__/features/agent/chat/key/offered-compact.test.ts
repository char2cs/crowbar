import { afterEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/chat/lib/offered-compact.test.ts
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { offeredCompact } from '@/features/agent/chat/key/offered-compact'
import { ApiError } from '@/lib/errors/problem/api-error'
=======
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { offeredCompact } from '@/features/agent/chat/key/offered-compact'
import { ApiError } from '@/lib/errors/problem/api-error'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/chat/key/offered-compact.test.ts
import * as errors from '@/lib/errors/report'

afterEach(() => vi.restoreAllMocks())

describe('offeredCompact', () => {
  it('is not offered while the agent is busy', () => {
    expect(offeredCompact('w1', 'c1', 'withheld')).toBeUndefined()
  })

  it('reports a refused compact instead of throwing it at the page', async () => {
    const busy = new ApiError('chat is busy', 409, 'conflict')
    const compact = vi.spyOn(commands, 'compactChat').mockRejectedValue(busy)
    const reported = vi.spyOn(errors, 'report').mockImplementation(() => {})

    offeredCompact('w1', 'c1', 'offered')?.()

    await vi.waitFor(() =>
      expect(reported).toHaveBeenCalledWith(busy, { action: 'Couldn’t compact the chat' }),
    )
    expect(compact).toHaveBeenCalledWith('w1', 'c1')
  })
})
