import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'
import { DeviceRow } from '@/features/settings/components/tabs/device/device-row'

const device = {
  id: 'd1',
  name: 'Phone',
  pairedAt: '2026-01-02T00:00:00.000Z',
  lastSeen: '2026-02-03T00:00:00.000Z',
} as PairedDevice

describe('DeviceRow', () => {
  it.each([
    ['paired and last seen', device, /Paired .* · Last seen /],
    [
      'paired only',
      { ...device, lastSeen: undefined } as unknown as PairedDevice,
      /^Paired [^·]*$/,
    ],
  ])('describes a device %s', (_name, subject, detail) => {
    render(<DeviceRow device={subject} isThisComputer={false} onRevoke={vi.fn()} />)

    expect(screen.getByText(detail)).toBeInTheDocument()
  })

  it('revokes the device from its button', async () => {
    const onRevoke = vi.fn()
    render(<DeviceRow device={device} isThisComputer={false} onRevoke={onRevoke} />)

    await userEvent.click(screen.getByRole('button', { name: 'Revoke Phone' }))

    expect(onRevoke).toHaveBeenCalledWith(device)
  })

  it('offers no revoke for this computer', () => {
    render(<DeviceRow device={device} isThisComputer onRevoke={vi.fn()} />)

    expect(screen.getByText('This computer')).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })
})
