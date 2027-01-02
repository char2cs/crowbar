import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { StepLines } from '@/features/agent/transcript/rows/work/steps/step-lines'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'

beforeEach(() => {
  resetChatStore()
})

describe('StepLines', () => {
  it.each([
    ['nothing finished yet', ['pre'] as const, 0],
    ['one finished', ['pre', 'post'] as const, 1],
  ])('with %s draws %i lines', (_name, phases, lines) => {
    const l = ledger()
    seedFeed('chat-1', [l.start('turn-1'), ...phases.map((p) => l.tool('turn-1', 'c1', p))])

    const { container } = render(<StepLines chatId="chat-1" id="g:t:c1" members={['t:c1']} />)

    expect(screen.queryAllByTestId('agent-activity-tool')).toHaveLength(lines)
    expect(container.childElementCount).toBe(lines)
  })
})
