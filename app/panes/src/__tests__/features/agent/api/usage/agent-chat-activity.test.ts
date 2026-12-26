import { describe, expect, it } from 'vitest'

import { mapChoice } from '@/features/agent/api/usage/agent-chat-activity'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'

const bare = { id: 'k1', turnId: 't', seq: 1, kind: 'question', at: 'x' } as AgentChoice

const answered = {
  ...bare,
  kind: 'tool_permission',
  options: [{ id: 'allow', kind: 'allow', label: 'Allow' }],
  pending: true,
  answerable: true,
} as AgentChoice

describe('mapChoice', () => {
  it.each([
    [
      'grounds an absent answerable, pending, multi and option list',
      bare,
      { answerable: false, pending: false, multi: false, options: [] },
    ],
    [
      'keeps what the daemon did say',
      answered,
      {
        pending: true,
        answerable: true,
        options: [{ id: 'allow', kind: 'allow', label: 'Allow' }],
      },
    ],
  ])('%s', (_name, input, expected) => {
    expect(mapChoice(input)).toMatchObject(expected)
  })

  it('carries every question of a multi-question prompt', () => {
    const choice = mapChoice({
      ...bare,
      questions: [
        { id: 'q0', text: 'Which language?', options: [] },
        { id: 'q1', text: 'Which databases?', multi: true, options: [] },
      ],
    })
    expect(choice.questions).toHaveLength(2)
    expect(choice.questions?.[1]).toMatchObject({ id: 'q1', multi: true })
  })

  it('leaves an absent question list absent', () => {
    expect(mapChoice(bare).questions).toBeUndefined()
  })
})
