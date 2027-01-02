import type { ReactNode } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import {
  changeDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { ChatBody } from '@/features/agent/chat/view/chat-body'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatState } from '@/features/agent/chat/chat-state'

vi.mock('@/features/agent/transcript/agent-transcript', () => ({
  AgentTranscript: () => <div>transcript</div>,
}))
vi.mock('@/features/agent/chat/dock/chat-dock', () => ({
  ChatDock: (p: { note?: string; waiting?: ReactNode }) => (
    <div>
      {`dock ${p.note ?? ''}`}
      {p.waiting}
    </div>
  ),
}))
vi.mock('@/features/agent/chat/send/chat-composer-props', () => ({
  composerProps: () => ({}),
  footerProps: () => ({}),
}))

const props = {
  chatId: 'chat-1',
  wsId: 'ws-1',
  providerId: '',
  provider: 'claude',
  providers: [],
  active: true,
  visible: true,
} as unknown as AgentChatViewProps

const phases = {
  history: { blank: false, settling: false },
  blank: { blank: true, settling: false },
  settling: { blank: false, settling: true },
}

const stateOf = (phase: keyof typeof phases) =>
  ({
    blank: { ...phases[phase], dock: { dockHeight: 0, dockTop: 0, dockRef: { current: null } } },
    feed: { facts: { status: 'live', working: false, plan: undefined }, initialScrollPosition: 0 },
    draft: { composer: { stashPickerOpen: false, error: '' }, editPrompt: vi.fn() },
    actions: { rowActions: {}, onStopShell: undefined },
  }) as unknown as ChatState

const input = { pickerOpen: false } as unknown as ChatInput

describe('ChatBody', () => {
  it.each([
    { phase: 'history' as const, transcript: true, dock: true },
    { phase: 'blank' as const, transcript: false, dock: true },
    { phase: 'settling' as const, transcript: true, dock: false },
  ])('$phase: transcript $transcript, dock $dock', ({ phase, transcript, dock }) => {
    render(<ChatBody props={props} state={stateOf(phase)} input={input} surface={null} />)
    expect(screen.queryByText('transcript') !== null).toBe(transcript)
    expect(screen.queryByText(/^dock/) !== null).toBe(dock)
  })

  it('tells the user when the chat has no agent', () => {
    const noAgent = { ...props, provider: '' } as AgentChatViewProps
    render(<ChatBody props={noAgent} state={stateOf('history')} input={input} surface={null} />)
    expect(screen.getByText(/No agent is installed/)).toBeInTheDocument()
  })
  it.each([
    { how: 'waiting', handingOver: false, told: true },
    { how: 'on their way', handingOver: true, told: false },
  ])('names the files that are not sent: $how, told $told', ({ handingOver, told }) => {
    const state = stateOf('blank')
    Object.assign(state.feed, { handingOver, unsentFiles: [new File(['x'], 'a.txt')] })
    render(<ChatBody props={props} state={state} input={input} surface={null} />)
    expect(screen.queryAllByText(/a\.txt/).length > 0).toBe(told)
  })

  it('shows a waiting file with the message, to be taken off again', async () => {
    await changeDraftFiles('chat-1', () => [new File(['x'], 'a.txt')])
    const state = stateOf('history')
    const held = await storedDraftFiles('chat-1')
    Object.assign(state.feed, { handingOver: false, unsentFiles: held })
    render(<ChatBody props={props} state={state} input={input} surface={null} />)
    expect(screen.getByText('Waiting')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Remove a.txt' }))

    await vi.waitFor(async () => expect(await storedDraftFiles('chat-1')).toBeUndefined())
  })
})
