import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { AgentTelemetry } from '@/features/agent/api/agent-chat-reads'
import { AgentContextGauge } from '@/features/agent/controls/context-gauge'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/utils/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/utils/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
const chrome = vi.hoisted(() => ({
  native: false,
  show: vi.fn(),
  listener: null as null | ((intent: { type: string; id?: string }) => void),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  hasNativeChrome: () => chrome.native,
  setNativePlusMenu: chrome.show,
  onNativeChromeIntent: (cb: typeof chrome.listener) => {
    chrome.listener = cb
    return () => {
      chrome.listener = null
    }
  },
}))
afterEach(() => {
  platform.mobile = false
  chrome.native = false
  chrome.show.mockClear()
})

function telemetry(overrides: Partial<AgentTelemetry> = {}): AgentTelemetry {
  return { observedAt: '2026-08-24T12:00:00Z', source: 'callback', ...overrides }
}

const reported = (usedPercent: number) => telemetry({ context: { usedPercent } })

describe('AgentContextGauge', () => {
  it('names no percentage when the provider has not reported', () => {
    render(<AgentContextGauge telemetry={null} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('names the percentage without drawing a ring', () => {
    render(<AgentContextGauge telemetry={reported(12)} />)
    const pill = screen.getByTestId('agent-context-gauge')
    expect(pill).toHaveTextContent(/12%\s*context/)
    expect(pill.querySelector('i')).toBeNull()
  })

  it('does the same when a report carries no context usage', () => {
    render(<AgentContextGauge telemetry={telemetry()} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('stands before a report, on both surfaces', () => {
    const { unmount } = render(<AgentContextGauge telemetry={null} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
    unmount()
    platform.mobile = true
    render(<AgentContextGauge telemetry={null} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('warns while the conversation is compacted', () => {
    render(<AgentContextGauge telemetry={null} compacting />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveAttribute('data-level', 'warn')
  })

  it('says "N% context" on the desktop and just "N%" on the phone', () => {
    const { unmount } = render(<AgentContextGauge telemetry={reported(38)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^38% context$/)
    unmount()
    platform.mobile = true
    render(<AgentContextGauge telemetry={reported(38)} />)
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^38%$/)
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
    render(
      <AgentContextGauge
        telemetry={telemetry({
          context: { usedPercent: 20, usedTokens: 40_000, capacityTokens: 200_000 },
          rateLimits: [{ id: 'five_hour', label: '5-hour', usedPercent: 12 }],
          cost: { totalUsd: 0.4213 },
        })}
      />,
    )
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

    it('opens the native sheet on the phone instead of a web menu, and Compact runs it', () => {
      chrome.native = true
      const onCompact = vi.fn()
      render(<AgentContextGauge telemetry={reported(61)} onCompact={onCompact} />)
      fireEvent.click(screen.getByTestId('agent-context-gauge'))

      expect(screen.queryByRole('menuitem')).toBeNull()
      expect(chrome.show).toHaveBeenLastCalledWith({
        open: true,
        title: 'Context',
        items: [
          {
            id: 'compact',
            title: 'Compact conversation',
            icon: 'ArrowClockwise',
            hint: null,
            divider: false,
          },
        ],
      })
      act(() => chrome.listener?.({ type: 'pickPlusItem', id: 'compact' }))
      expect(onCompact).toHaveBeenCalledTimes(1)
      expect(chrome.listener).toBeNull()
    })
  })
})
