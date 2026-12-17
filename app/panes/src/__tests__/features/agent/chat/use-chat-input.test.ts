import { describe, expect, it } from 'vitest'
import type { AgentChatViewProps } from '@/features/agent/chat/agent-chat-view-props'
import { missingAgentNote } from '@/features/agent/chat/use-chat-input'

const provider = (over: Record<string, unknown>) => ({ id: 'claude', ...over })

const propsOf = (over: Record<string, unknown>) =>
  ({ provider: '', providers: [], ...over }) as unknown as AgentChatViewProps

describe('missingAgentNote', () => {
  it.each([
    { name: 'an agent is selected', props: { provider: 'claude' }, note: undefined },
    {
      name: 'selection not known yet',
      props: { selectionKnown: false, providers: [] },
      note: undefined,
    },
    {
      name: 'no agent, one is ready',
      props: { providers: [provider({ connected: true, enabled: true })] },
      note: 'This chat has no agent yet. Pick one, then send a message to start it.',
    },
    {
      name: 'no agent, installed but disabled',
      props: { providers: [provider({ connected: true, enabled: false })] },
      note: 'No agent is installed. Add one in Settings → Agents to start this chat.',
    },
    {
      name: 'no agent, none installed',
      props: { providers: [] },
      note: 'No agent is installed. Add one in Settings → Agents to start this chat.',
    },
  ])('$name', ({ props, note }) => {
    expect(missingAgentNote(propsOf(props))).toBe(note)
  })
})
