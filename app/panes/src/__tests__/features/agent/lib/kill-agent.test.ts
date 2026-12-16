import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/agent-chat-commands', () => ({ killChat: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog-service', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/lib/errors/report', () => ({ report: vi.fn() }))

import { confirmAndKillAgent } from '@/features/agent/lib/kill-agent'
import { killChat } from '@/features/agent/api/agent-chat-commands'
import { primitiveConfirm } from '@/components/ui/primitive-dialog-service'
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

  it('warns how many clients are attached before killing', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValue(false)

    await confirmAndKillAgent({ ...session, viewers: 2 })

    expect(primitiveConfirm).toHaveBeenCalledWith(
      expect.stringContaining('2 clients are attached'),
      expect.objectContaining({ destructive: true }),
    )
  })

  it('names the chat and who is attached when asking', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValue(false)

    await confirmAndKillAgent({ ...session, viewers: 1 })

    expect(primitiveConfirm).toHaveBeenCalledWith(
      expect.stringContaining('One client is attached'),
      expect.objectContaining({ title: 'Kill the agent on \u201cFix login\u201d?' }),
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
