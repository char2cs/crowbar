import { beforeEach, describe, expect, it, vi } from 'vitest'

<<<<<<< HEAD:app/panes/src/__tests__/features/agent/lib/kill-agent.test.ts
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({ killChat: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/lib/errors/report', () => ({ report: vi.fn() }))

import { confirmAndKillAgent } from '@/features/agent/lib/chat/kill-agent'
import { killChat } from '@/features/agent/api/chat/agent-chat-commands'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
=======
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({ killChat: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/lib/errors/report', () => ({ report: vi.fn() }))

import { confirmAndKillAgent } from '@/features/agent/lib/chat/kill-agent'
import { killChat } from '@/features/agent/api/chat/agent-chat-commands'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/lib/chat/kill-agent.test.ts
import { report } from '@/lib/errors/report'

const session = { hostId: 'host-1', chatId: 'c1', title: 'Fix login', viewers: 0 }

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(killChat).mockResolvedValue(undefined)
})

describe('confirmAndKillAgent', () => {
  it('kills the chat’s agent on its host once the user confirms', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValue(true)

    await expect(confirmAndKillAgent(session)).resolves.toBe(true)

    expect(killChat).toHaveBeenCalledExactlyOnceWith('host-1', 'c1')
  })

  it('kills nothing when the user keeps it running', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValue(false)

    await expect(confirmAndKillAgent(session)).resolves.toBe(false)

    expect(killChat).not.toHaveBeenCalled()
  })

  it.each([
    [2, '2 clients are attached'],
    [1, 'One client is attached'],
  ])('warns who is attached before killing (%i viewers)', async (viewers, warning) => {
    vi.mocked(primitiveConfirm).mockResolvedValue(false)

    await confirmAndKillAgent({ ...session, viewers })

    expect(primitiveConfirm).toHaveBeenCalledWith(
      expect.stringContaining(warning),
      expect.objectContaining({
        destructive: true,
        title: 'Kill the agent on \u201cFix login\u201d?',
      }),
    )
  })

  it('says so when the kill is refused', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValue(true)
    const refusal = new Error('daemon unreachable')
    vi.mocked(killChat).mockRejectedValue(refusal)

    await expect(confirmAndKillAgent(session)).resolves.toBe(false)

    expect(report).toHaveBeenCalledWith(refusal, { action: expect.stringContaining('Fix login') })
  })
})
