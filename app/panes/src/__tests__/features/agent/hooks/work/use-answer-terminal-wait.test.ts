import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const answerTerminalWait = vi.fn()
const report = vi.fn()
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  answerTerminalWait: (...args: unknown[]) => answerTerminalWait(...args),
}))
vi.mock('@/lib/errors/report', () => ({ report: (...args: unknown[]) => report(...args) }))

import { useAnswerTerminalWait } from '@/features/agent/hooks/work/use-answer-terminal-wait'

describe('useAnswerTerminalWait', () => {
  beforeEach(() => {
    answerTerminalWait.mockReset()
    report.mockReset()
  })

  it('sends the answer for the chat it was made for', () => {
    answerTerminalWait.mockResolvedValue(undefined)
    const { result } = renderHook(() => useAnswerTerminalWait('w1', 'c1'))
    result.current('a1')
    expect(answerTerminalWait).toHaveBeenCalledWith('w1', 'c1', 'a1')
  })

  it('reports an answer the daemon refused', async () => {
    const failure = new Error('gone')
    answerTerminalWait.mockRejectedValue(failure)
    const { result } = renderHook(() => useAnswerTerminalWait('w1', 'c1'))
    result.current('a1')
    await vi.waitFor(() =>
      expect(report).toHaveBeenCalledWith(failure, { action: "Couldn't send that answer" }),
    )
  })
})
