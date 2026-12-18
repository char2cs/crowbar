import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'
import { PairedDevicesSection } from '@/features/settings/components/tabs/device/paired-devices-section'

const phone = { id: 'd1', name: 'Phone', pairedAt: '2026-01-02T00:00:00.000Z' } as PairedDevice
const enabled = { enabled: true } as DeviceAccess
const disabled = { enabled: false } as DeviceAccess

const section = (patch: Partial<Parameters<typeof PairedDevicesSection>[0]> = {}) => (
  <PairedDevicesSection
    access={enabled}
    devices={[phone]}
    thisComputerId={undefined}
    remote={false}
    minted={null}
    onRevoke={vi.fn()}
    onNewCode={vi.fn()}
    onCloseOffer={vi.fn()}
    {...patch}
  />
)

describe('PairedDevicesSection', () => {
  it('lists the paired devices and starts pairing', async () => {
    const onNewCode = vi.fn()
    render(section({ onNewCode }))
    expect(screen.getByText('Phone')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Add a device' }))

    expect(onNewCode).toHaveBeenCalledTimes(1)
  })

  it('says so when no device is paired', () => {
    render(section({ devices: [] }))

    expect(screen.getByText('No devices paired yet.')).toBeInTheDocument()
  })

  it.each([
    ['locally', false, 'Turn on device connections first.'],
    ['on a remote instance', true, 'Device connections are off on that computer.'],
  ])('explains why pairing is disabled %s', (_name, remote, hint) => {
    render(section({ access: disabled, remote }))

    expect(screen.getByRole('button', { name: 'Add a device' })).toBeDisabled()
    expect(screen.getByText(hint)).toBeInTheDocument()
  })

  it('revokes a device through its row', async () => {
    const onRevoke = vi.fn()
    render(section({ onRevoke }))

    await userEvent.click(screen.getByRole('button', { name: 'Revoke Phone' }))

    expect(onRevoke).toHaveBeenCalledWith(phone)
  })
})
