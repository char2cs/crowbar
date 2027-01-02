import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { AgentContextGauge } from '@/features/agent/controls/agent-context-gauge'

function telemetry(overrides: Partial<AgentTelemetry> = {}): AgentTelemetry {
  return { observedAt: '2026-08-24T12:00:00Z', source: 'callback', ...overrides }
}

const reported = (usedPercent: number) => telemetry({ context: { usedPercent } })

const FULL_REPORT = telemetry({
  context: { usedPercent: 20, usedTokens: 40_000, capacityTokens: 200_000 },
  rateLimits: [{ id: 'five_hour', label: '5-hour', usedPercent: 12 }],
  cost: { totalUsd: 0.4213 },
})

describe('AgentContextGauge', () => {
  it.each([
    { name: 'the provider has not reported', report: null },
    { name: 'a report carries no context usage', report: telemetry() },
  ])('names no percentage when $name', ({ report }) => {
    render(<AgentContextGauge telemetry={report} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('names the percentage without drawing a ring', () => {
    render(<AgentContextGauge telemetry={reported(12)} />)
    const pill = screen.getByTestId('agent-context-gauge')
    expect(pill).toHaveTextContent(/12%\s*context/)
    expect(pill.querySelector('i')).toBeNull()
  })

  it('stands before a report', () => {
    render(<AgentContextGauge telemetry={null} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('warns while the conversation is compacted', () => {
    render(<AgentContextGauge telemetry={null} compacting />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveAttribute('data-level', 'warn')
  })

  it('says how much of the context is used', () => {
    render(<AgentContextGauge telemetry={reported(38)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^38% context$/)
  })

  it('rounds the percentage it names', () => {
    render(<AgentContextGauge telemetry={reported(61.4)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent('61%')
  })

  it('never names more than full on a provider that over-reports', () => {
    render(<AgentContextGauge telemetry={reported(140)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent('100%')
  })

  it('warns once a compaction is imminent', () => {
    const { rerender } = render(<AgentContextGauge telemetry={reported(84)} />)
    expect(screen.getByTestId('agent-context-gauge')).not.toHaveAttribute('data-level', 'warn')
    rerender(<AgentContextGauge telemetry={reported(85)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveAttribute('data-level', 'warn')
  })

  it('shows the tokens, the limit windows and the cost in its tooltip', async () => {
    render(<AgentContextGauge telemetry={FULL_REPORT} />)
    const pill = screen.getByTestId('agent-context-gauge')
    expect(pill).not.toHaveAttribute('title')
    fireEvent.pointerEnter(pill)
    fireEvent.mouseEnter(pill)
    fireEvent.mouseMove(pill)
    fireEvent.pointerMove(pill)
    const tip = await screen.findByText(/40,000 of 200,000 tokens/, {
      selector: '[data-slot="tooltip-content"]',
    })
    expect(tip.textContent).toContain('5-hour: 12%')
    expect(tip.textContent).toContain('$0.4213')
  })

  it.each([
    { name: 'nothing without a report', report: null, shows: false },
    { name: 'nothing for a report without usage', report: telemetry(), shows: false },
    { name: 'a known percentage', report: reported(12), shows: true },
  ])('shows on a phone $name', ({ report, shows }) => {
    setDevice('phone')
    render(<AgentContextGauge telemetry={report} onCompact={vi.fn()} />)
    expect(screen.queryByTestId('agent-context-gauge') !== null).toBe(shows)
    setDevice('computer')
  })

  describe('compaction', () => {
    it('is a plain report when compaction is not offered', () => {
      render(<AgentContextGauge telemetry={reported(61)} />)
      expect(screen.getByTestId('agent-context-gauge').tagName).toBe('SPAN')
    })

    it('is a menu button once offered, whose Compact item runs it and closes the menu', async () => {
      const onCompact = vi.fn()
      render(<AgentContextGauge telemetry={reported(61)} onCompact={onCompact} />)
      const pill = screen.getByTestId('agent-context-gauge')
      expect(pill.tagName).toBe('BUTTON')
      expect(onCompact).not.toHaveBeenCalled()

      fireEvent.click(pill)
      fireEvent.click(screen.getByRole('menuitem', { name: 'Compact conversation' }))
      expect(onCompact).toHaveBeenCalledTimes(1)
      await waitFor(() => expect(screen.queryByRole('menuitem')).not.toBeInTheDocument())
    })

    it('still offers Compact, and no invented 0%, when there is no usage report', () => {
      const onCompact = vi.fn()
      render(<AgentContextGauge telemetry={null} onCompact={onCompact} />)
      const pill = screen.getByTestId('agent-context-gauge')
      expect(pill).toHaveTextContent(/^context$/)
      fireEvent.click(pill)
      expect(onCompact).toHaveBeenCalledTimes(1)
    })
  })
})
