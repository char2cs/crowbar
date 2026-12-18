import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { HostStatusIcon } from '@/features/hosts/components/status/host-status-icon'
import { HostStatusDot } from '@/features/hosts/components/status/host-status-dot'
describe('HostStatusIcon', () => {
  it.each([
    ['up', 'online', 'Online'],
    ['no-live-stream', 'online', 'Online — no live stream'],
    ['down', 'offline', 'Offline'],
    ['not-available', 'offline', 'Host not available'],
    ['needs-repair', 'needs-attention', 'Needs pairing again'],
    ['unknown', 'unsettled', 'Status unknown'],
    ['probing', 'unsettled', 'Checking…'],
  ] as const)('a host that is %s gets an %s dot labelled %j', async (state, tone, words) => {
    render(<HostStatusIcon hostId="h1" state={state} />)
    const dot = screen.getByRole('img', { name: words })

    expect(dot).toHaveAttribute('data-host-state', state)
    expect(dot).toHaveAttribute('data-host-tone', tone)
    expect(dot).not.toHaveAttribute('title')
    fireEvent.pointerEnter(dot)
    fireEvent.mouseEnter(dot)
    fireEvent.focus(dot)
    expect(
      await screen.findByText(words, { selector: '[data-slot="tooltip-content"]' }),
    ).toBeInTheDocument()
  })

  it('draws this machine for the local host and a cloud for a paired one', () => {
    const { container, rerender } = render(<HostStatusIcon hostId="local" state="up" />)
    expect(container.querySelector('svg')).toHaveAttribute('data-host-place', 'local')

    rerender(<HostStatusIcon hostId="h1" state="up" />)
    expect(container.querySelector('svg')).toHaveAttribute('data-host-place', 'remote')
  })

  it('is read as its dot alone', () => {
    render(<HostStatusIcon hostId="h1" state="down" />)

    expect(screen.getAllByRole('img')).toEqual([screen.getByTestId('host-status-h1')])
  })

  it('can leave its dot without a tooltip, still named in words', () => {
    vi.useFakeTimers()
    render(<HostStatusIcon hostId="h1" state="down" showTitle={false} />)
    const dot = screen.getByRole('img', { name: 'Offline' })

    fireEvent.pointerEnter(dot)
    fireEvent.mouseEnter(dot)
    act(() => void vi.advanceTimersByTime(1000))

    expect(document.querySelector('[data-slot="tooltip-content"]')).toBeNull()
    vi.useRealTimers()
  })
})

describe('HostStatusDot', () => {
  it.each([
    ['up', 'online'],
    ['down', 'offline'],
    ['needs-repair', 'needs-attention'],
    ['probing', 'unsettled'],
  ] as const)('a host that is %s marks what it sits on with an %s dot', (state, tone) => {
    render(
      <HostStatusDot hostId="h1" state={state}>
        <span>mark</span>
      </HostStatusDot>,
    )
    const dot = screen.getByTestId('host-status-h1')

    expect(screen.getByText('mark')).toBeVisible()
    expect(dot).toHaveAttribute('data-host-tone', tone)
    render(<HostStatusIcon hostId="h2" state={state} />)
    expect(screen.getByTestId('host-status-h2')).toHaveAttribute('data-host-tone', tone)
  })

  it('is silent unless labelled', () => {
    render(
      <HostStatusDot hostId="h1" state="down">
        <span>mark</span>
      </HostStatusDot>,
    )

    expect(screen.queryByRole('img')).toBeNull()
    expect(screen.getByTestId('host-status-h1')).toHaveAttribute('aria-hidden', 'true')
  })
})
