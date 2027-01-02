import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TurnWork } from '@/features/agent/transcript/rows/work/steps/turn-work'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const PHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'
const DESKTOP = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)'

beforeEach(() => {
  resetChatStore()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('TurnWork', () => {
  it.each([
    ['a running turn on a phone', PHONE, false, 'lines'],
    ['a finished turn on a phone', PHONE, true, 'a fold'],
    ['a running turn on the desktop', DESKTOP, false, 'a fold'],
  ])('draws %s as %s', (_name, agent, over, drawn) => {
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(agent)
    const l = ledger()
    const turn = [l.start('turn-1'), l.tool('turn-1', 'c1', 'pre'), l.tool('turn-1', 'c1', 'post')]
    seedFeed('chat-1', over ? [...turn, l.end('turn-1')] : turn)

    render(<TurnWork chatId="chat-1" id="g:t:c1" members={['t:c1']} />)

    expect(screen.queryByRole('button', { name: /1 step/ }) ? 'a fold' : 'lines').toBe(drawn)
  })
})
