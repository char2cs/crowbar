import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { HostEntryText } from '@/components/layout/connection/host-entry-text'

describe('HostEntryText', () => {
  it.each([
    ['ok', 'homelab ok'],
    ['down', 'homelab DOWN'],
    ['repair', 'homelab repair'],
  ] as const)('reads a host in state %s as %s and tags the state', (net, text) => {
    render(<HostEntryText name="homelab" net={net} />)
    expect(screen.getByText(text)).toHaveAttribute('data-host-net', net)
  })
})
