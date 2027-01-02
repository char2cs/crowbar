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

  it('counts the steps that are not loaded among the earlier ones', () => {
    const l = ledger()
    const calls = ['c1', 'c2', 'c3', 'c4', 'c5', 'c6']
    seedFeed('chat-1', [l.start('turn-1'), ...calls.map((c) => l.tool('turn-1', c, 'post'))])
    const members = calls.map((c) => `t:${c}`)
    const before = { steps: 9_994, since: '' }

    render(<StepLines chatId="chat-1" id="g:t:c1" members={members} before={before} />)

    expect(screen.getByRole('button', { name: '9995 earlier steps' })).toBeInTheDocument()
  })
})
