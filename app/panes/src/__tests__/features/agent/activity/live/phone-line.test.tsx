import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { WorkingLine } from '@/features/agent/activity/working-line'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'

const TOOL: ToolItem = {
  kind: 'tool',
  id: 't:c1',
  seq: 1,
  turnId: 'turn-1',
  at: '2026-08-18T12:00:00Z',
  toolId: 'c1',
  scope: '',
  body: { toolId: 'c1', phase: 'pre', kind: 'execute', target: 'bun test' },
  status: 'running',
  family: 'execute',
}

describe('PhoneLine', () => {
  const since = '2026-08-18T12:00:00Z'

  beforeEach(() => {
    setDevice('phone')
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-08-18T12:01:05Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
    setDevice('computer')
  })

  it.each([
    { name: 'a tool', facts: { activeTool: TOOL }, says: 'Runningbun test1:05', spins: true },
    { name: 'a thought', facts: { reasoning: 'Reading' }, says: 'Reading1:05', spins: true },
    { name: 'an answer', facts: { streaming: true }, says: 'Working1:05', spins: true },
    { name: 'a plan step', facts: { activeTodo: 'Look' }, says: 'Working1:05', spins: true },
    {
      name: 'a question',
      facts: { asking: true, reasoning: 'Hmm' },
      says: 'Waiting for your answer1:05',
      spins: false,
    },
    { name: 'a stop', facts: { asking: true, stopping: true }, says: 'Stopping…1:05', spins: true },
  ])('says what goes on and for how long in one line for $name', ({ facts, says, spins }) => {
    render(<WorkingLine working since={since} {...facts} />)
    expect(screen.getByTestId('agent-activity-strip')).toHaveTextContent(says)
    expect(screen.queryByRole('status') !== null).toBe(spins)
  })

  it.each([
    ['compaction', { compacting: true }],
    ['subagents alone', { agents: 2 }],
  ])('leaves %s to what shows it elsewhere', (_, facts) => {
    const { container } = render(<WorkingLine working since={since} {...facts} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('shows no time while it connects', () => {
    render(<WorkingLine working={false} since={since} connecting="Connecting…" />)
    expect(screen.getByTestId('agent-activity-strip')).toHaveTextContent(/^Connecting…$/)
  })
})
