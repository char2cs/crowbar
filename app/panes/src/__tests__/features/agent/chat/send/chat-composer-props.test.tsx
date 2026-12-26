import { describe, expect, it, vi } from 'vitest'
import { composerProps, footerProps } from '@/features/agent/chat/send/chat-composer-props'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatState } from '@/features/agent/chat/chat-state'

const props = {
  wsId: 'ws-1',
  chatId: 'chat-1',
  providers: [],
  active: true,
  visible: true,
  isActivePane: false,
  canSend: true,
  presentation: 'chat',
  onSelectionChange: vi.fn(),
  onSelectPresentation: vi.fn(),
  onOpenTerminal: vi.fn(),
} as unknown as AgentChatViewProps

const state = {
  feed: {
    facts: { asks: [], working: true, compacting: false },
    handingOver: false,
    unfollowed: 'lost',
    telemetry: undefined,
  },
  draft: {
    composer: { editorRef: { current: null }, noteShape: vi.fn(), stashes: [] },
    prompts: { sending: false, unsupported: false },
  },
  view: { shownModel: 'opus', providerLabel: 'Claude', effectiveProvider: undefined },
  blank: { greeting: 'hi', emptyDocRef: { current: null } },
  actions: { onCompact: undefined },
} as unknown as ChatState

const input = {
  canStop: true,
  picker: { highlighted: 2 },
  handleKeyDown: vi.fn(),
  send: vi.fn(),
  stop: vi.fn(),
} as unknown as ChatInput

describe('composerProps', () => {
  it('derives the composer state from the chat state', () => {
    expect(composerProps(props, state, input)).toMatchObject({
      greeting: 'hi',
      focused: false,
      live: true,
      offline: false,
      working: true,
      feedError: 'lost',
      canStop: true,
      slashOpen: true,
      terminalWait: undefined,
      headerClearancePx: 0,
    })
  })

  it.each([
    { name: 'not waiting', over: {}, wait: undefined },
    {
      name: 'waiting on an ask',
      over: { terminalWaiting: true, terminalWaitKind: 'ask' },
      wait: { kind: 'ask', answers: undefined },
    },
  ])('terminal wait while $name', ({ over, wait }) => {
    expect(composerProps({ ...props, ...over }, state, input).terminalWait).toEqual(wait)
  })

  it('offers the stashed prompts only while there are some', () => {
    const openStashes = vi.fn()
    const composer = { ...state.draft.composer, stashes: [{}], openStashes }
    const held = { ...state, draft: { ...state.draft, composer } } as unknown as ChatState
    expect(composerProps(props, state, input).onRestoreStash).toBeUndefined()
    expect(composerProps(props, held, input).onRestoreStash).toBe(openStashes)
  })

  it('send runs the input send with no override text', () => {
    composerProps(props, state, input).onSend()
    expect(input.send).toHaveBeenCalledWith()
  })
})

describe('footerProps', () => {
  it('carries the selection and model', () => {
    expect(footerProps(props, state)).toMatchObject({
      model: 'opus',
      compacting: false,
      permission: { wsId: 'ws-1', chatId: 'chat-1' },
      viewSwitch: null,
    })
  })
})
