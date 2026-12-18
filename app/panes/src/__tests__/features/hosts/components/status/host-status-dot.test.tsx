import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { HostStatusDot } from '@/features/hosts/components/status/host-status-dot'

describe('HostStatusDot', () => {
  it.each([
    ['unlabelled', false, 'aria-hidden', 'true'],
    ['labelled', true, 'aria-label', 'Online'],
  ])('a %s dot carries %s=%s', (_name, labelled, attribute, value) => {
    render(
      <HostStatusDot hostId="h1" state="up" labelled={labelled}>
        <span>icon</span>
      </HostStatusDot>,
    )
    const dot = screen.getByTestId('host-status-h1')
    expect(dot.getAttribute(attribute)).toBe(value)
    expect(dot.getAttribute('data-host-tone')).toBe('online')
  })

  it('shows the children it badges', () => {
    render(
      <HostStatusDot hostId="h1" state="down">
        <span>icon</span>
      </HostStatusDot>,
    )
    expect(screen.getByText('icon')).toBeTruthy()
  })
})
