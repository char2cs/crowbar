import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { WorkingLine } from '@/features/agent/activity/working-line'
import '@/features/agent/styles/activity-working.css'
import '@/features/agent/styles/chat-fingers.css'
import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { toolFamily } from '@/features/agent/transcript/lib/tool-family'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'

function running(body: Partial<ToolCallBody>): ToolItem {
  const full = { toolId: 'c1', phase: 'pre' as const, ...body }
  return {
    kind: 'tool',
    id: 't:c1',
    seq: 1,
    turnId: 'turn-1',
    at: '2026-08-18T12:00:00Z',
    toolId: full.toolId,
    scope: '',
    body: full,
    status: 'running',
    family: toolFamily(full),
  }
}

const openWork = { chatId: 'chat-1', id: 'g:t:c1', members: ['t:c1'] }

function seedRunningCall() {
  const l = ledger()
  seedFeed('chat-1', [
    l.start('turn-1'),
    l.row(
      'tool_call',
      { toolId: 'c1', phase: 'pre', kind: 'execute', target: 'bun test' },
      { turnId: 'turn-1' },
    ),
  ])
}

describe('WorkingLine', () => {
  beforeEach(resetChatStore)

  afterEach(() => {
    vi.useRealTimers()
  })

  it('reads the live elapsed clock in the same format as the tray rows', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-08-18T12:01:05Z'))
    render(<WorkingLine working since="2026-08-18T12:00:00Z" />)
    expect(screen.getByText('Working for 1m 05s')).toBeInTheDocument()
  })

  it('writes under a minute as plain seconds', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-08-18T12:00:08Z'))
    render(<WorkingLine working since="2026-08-18T12:00:00Z" />)
    expect(screen.getByText('Working for 8s')).toBeInTheDocument()
  })

  it('renders nothing at all when the chat is idle', () => {
    const { container } = render(<WorkingLine working={false} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('shows the plain working line when the agent reports nothing else', () => {
    render(<WorkingLine working />)
    expect(screen.getByTestId('agent-activity-strip')).toBeInTheDocument()
    expect(screen.queryByRole('list')).not.toBeInTheDocument()
  })

  it('draws nothing while compacting, with or without a turn', () => {
    const { container, rerender } = render(<WorkingLine working compacting />)
    expect(container).toBeEmptyDOMElement()
    rerender(<WorkingLine working={false} compacting />)
    expect(container).toBeEmptyDOMElement()
  })

  it("headlines the agent's own words instead of a flavour verb", () => {
    render(<WorkingLine working reasoning="**Clarifying** the wording" />)
    const verb = screen.getByTestId('agent-working-heading')
    expect(verb).toHaveTextContent('Clarifying the wording')
    expect(verb).not.toHaveTextContent('…')
    expect(screen.queryByTestId('agent-reasoning')).not.toBeInTheDocument()
  })

  it('headlines a bold title and keeps only the body below, never the same text twice', () => {
    render(
      <WorkingLine
        working
        reasoning={'**Checking the schema**\n\nThe table has no index on chat_id.'}
      />,
    )
    expect(screen.getByTestId('agent-working-heading')).toHaveTextContent('Checking the schema')
    const body = screen.getByTestId('agent-reasoning')
    expect(body).toHaveTextContent('The table has no index on chat_id.')
    expect(body).not.toHaveTextContent('Checking the schema')
  })

  it("updates the heading as the agent's words change and falls back when they stop", () => {
    const { rerender } = render(<WorkingLine working reasoning="First" />)
    const verb = () => screen.getByTestId('agent-working-heading')
    expect(verb()).toHaveTextContent('First')
    rerender(<WorkingLine working reasoning="Second" />)
    expect(verb()).toHaveTextContent('Second')
    rerender(<WorkingLine working />)
    expect(verb()).toHaveTextContent(/…$/)
  })

  it('shows the running tool as a verb and its subject', () => {
    render(<WorkingLine working activeTool={running({ kind: 'execute', target: 'bun test' })} />)
    expect(screen.getByTestId('agent-working-heading')).toHaveTextContent('Running')
    expect(screen.getByText('bun test')).toBeInTheDocument()
  })

  it.each([
    ['streaming answer text', { streaming: true }],
    ['the active plan step', { activeTodo: 'Survey docs' }],
  ])('keeps only the clock for %s', (_, facts) => {
    render(<WorkingLine working since="2026-08-18T12:00:00Z" {...facts} />)
    expect(screen.getByTestId('agent-activity-strip')).toHaveTextContent('Working for')
    expect(screen.queryByTestId('agent-working-heading')).toBeNull()
  })

  it.each([
    ['a pending request', { asking: true }],
    ['compaction', { compacting: true }],
    ['subagents alone', { agents: 2 }],
    ['a thought during a request', { asking: true, reasoning: 'Hmm' }],
  ])('draws nothing for %s when no work is open', (_, facts) => {
    const { container } = render(<WorkingLine working {...facts} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('opens the live line to the running rows', () => {
    seedRunningCall()
    render(<WorkingLine working openWork={openWork} />)
    const toggle = screen.getByRole('button', { name: /Working/ })
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByTestId('agent-activity-tool')).toBeNull()
    fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByTestId('agent-activity-tool')).toBeInTheDocument()
  })

  it.each([
    ['a pending request', { asking: true }],
    ['compaction', { compacting: true }],
    ['the active plan step', { activeTodo: 'Survey docs' }],
  ])('still offers the open work during %s', (_, facts) => {
    seedRunningCall()
    render(<WorkingLine working openWork={openWork} {...facts} />)
    expect(screen.queryByTestId('agent-working-heading')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Working/ }))
    expect(screen.getByTestId('agent-activity-tool')).toBeInTheDocument()
  })

  it('still says Stopping… while a request is pending', () => {
    render(<WorkingLine working asking stopping />)
    expect(screen.getByTestId('agent-working-heading')).toHaveTextContent('Stopping…')
  })

  it('announces its heading politely, never the clock', () => {
    render(<WorkingLine working reasoning="Reading a.ts" since="2026-08-18T12:00:00Z" />)
    const live = screen.getByTestId('agent-working-heading')
    expect(live).toHaveAttribute('aria-live', 'polite')
    expect(live).toHaveTextContent('Reading a.ts')
    expect(live).not.toHaveTextContent(/\d:\d\d/)
  })

  it.each([
    ['words starting to stream', { working: true, streaming: true }, 'agent-working-heading'],
    ['the turn ending', { working: false }, 'agent-activity-strip'],
  ])('eases out rather than snapping on %s', async (_, facts, leaving) => {
    seedRunningCall()
    const { rerender } = render(<WorkingLine working openWork={openWork} />)
    const line = screen.getByTestId(leaving)

    rerender(<WorkingLine {...facts} />)

    expect(line).toBeInTheDocument()
    await waitFor(() => expect(line).not.toBeInTheDocument())
  })

  it('names the connection the chat is waiting on while no turn runs', () => {
    render(<WorkingLine working={false} connecting="Connecting to Provider B…" />)
    expect(screen.getByTestId('agent-working-heading')).toHaveTextContent(
      'Connecting to Provider B…',
    )
  })
})

describe('the rule under the live line', () => {
  const PHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'
  const DESKTOP = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)'

  it.each([
    ['a phone', 'none', PHONE],
    ['the desktop', 'solid', DESKTOP],
  ])('on %s is drawn as %s', (_name, style, agent) => {
    const spy = vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(agent)
    render(
      <div className="agent-chat">
        <WorkingLine working activeTool={running({ kind: 'read' })} />
      </div>,
    )
    const strip = screen.getByTestId('agent-activity-strip')
    expect(getComputedStyle(strip).borderBottomStyle || 'none').toBe(style)
    spy.mockRestore()
  })
})
