import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AddDeviceDialog } from '@/features/hosts/components/dialog/add-device-dialog'
import type { Minted } from '@/features/hosts/types/device/minted'

const OFFER = {
  code: '123456',
  serverFingerprint: 'SHA256:abcd',
  addresses: ['homelab.lan:3737'],
  expiresAt: '2030-01-01T10:00:00Z',
}

function mount(minted: Minted | null) {
  const handlers = { onNewCode: vi.fn(), onClose: vi.fn() }
  render(<AddDeviceDialog minted={minted} {...handlers} />)
  return handlers
}

describe('AddDeviceDialog', () => {
  it.each([
    ['a ready offer shows its code grouped', { state: 'ready', offer: OFFER } as Minted, '123 456'],
    [
      'a ready offer shows its fingerprint',
      { state: 'ready', offer: OFFER } as Minted,
      'SHA256:abcd',
    ],
    [
      'a ready offer shows its address',
      { state: 'ready', offer: OFFER } as Minted,
      'homelab.lan:3737',
    ],
    ['a minting offer says so', { state: 'minting' } as Minted, 'Making a code…'],
    ['a failed offer says so', { state: 'failed' } as Minted, 'Couldn’t make a code'],
  ])('%s', (_name, minted, text) => {
    mount(minted)
    expect(screen.getByText(text, { exact: false })).toBeTruthy()
  })

  it('shows nothing while no offer is being made', () => {
    mount(null)
    expect(screen.queryByText('Add a device')).toBeNull()
  })

  it.each([
    ['New code', 'onNewCode'],
    ['Done', 'onClose'],
  ] as const)('the %s button calls %s', (label, handlerName) => {
    const handlers = mount({ state: 'ready', offer: OFFER })
    fireEvent.click(screen.getByRole('button', { name: label }))
    expect(handlers[handlerName]).toHaveBeenCalledOnce()
  })

  it('disables New code while a code is being made', () => {
    mount({ state: 'minting' })
    expect((screen.getByRole('button', { name: 'New code' }) as HTMLButtonElement).disabled).toBe(
      true,
    )
  })
})
