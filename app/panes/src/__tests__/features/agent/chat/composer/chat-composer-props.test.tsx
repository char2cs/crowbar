import { describe, expect, it, vi } from 'vitest'
import { composerProps, footerProps } from '@/features/agent/chat/composer/chat-composer-props'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/draft/chat-input'
import type { ChatState } from '@/features/agent/chat/state/chat-state'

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
    composer: { editorRef: { current: null }, noteShape: vi.fn() },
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
