import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'
import { DeviceAccessRows } from '@/features/settings/components/tabs/device/device-access-rows'

const off = { enabled: false, address: '0.0.0.0:3737', reachable: [] } as unknown as DeviceAccess
const on = { ...off, enabled: true, reachable: ['10.0.0.2:3737'] } as unknown as DeviceAccess

const rows = (patch: Partial<Parameters<typeof DeviceAccessRows>[0]> = {}) => (
  <DeviceAccessRows
    access={off}
    instanceName="homelab"
    remote={false}
    busy={false}
    address="0.0.0.0:3737"
    error={null}
    onAddressChange={vi.fn()}
    onToggle={vi.fn()}
    {...patch}
  />
)

describe('DeviceAccessRows', () => {
  it('lets the local owner switch connections on', async () => {
    const onToggle = vi.fn()
    render(rows({ onToggle }))

    await userEvent.click(screen.getByRole('switch', { name: 'Allow device connections' }))

    expect(onToggle).toHaveBeenCalledWith(true, expect.anything())
  })

  it.each([
    ['on', on, 'On'],
    ['off', off, 'Off'],
  ])('shows a remote instance as read-only %s', (_name, access, state) => {
    render(rows({ remote: true, access }))

    expect(screen.queryByRole('switch')).toBeNull()
    expect(screen.getByText(state)).toBeInTheDocument()
    expect(screen.queryByText('Listen address')).toBeNull()
  })

  it('shows where it listens while enabled and locks the address', () => {
    render(rows({ access: on }))

    expect(screen.getByText('10.0.0.2:3737')).toBeInTheDocument()
    expect(screen.getByRole('textbox')).toBeDisabled()
  })

  it('reports address edits while off', async () => {
    const onAddressChange = vi.fn()
    render(rows({ onAddressChange }))

    await userEvent.type(screen.getByRole('textbox'), '1')

    expect(onAddressChange).toHaveBeenCalled()
  })

  it('surfaces an error', () => {
    render(rows({ error: 'not the owner' }))

    expect(screen.getByRole('alert')).toHaveTextContent('not the owner')
  })
})
