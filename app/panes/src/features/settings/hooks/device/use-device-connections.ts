import { useState } from 'react'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import type { Minted } from '@/features/hosts/types/device/minted'
import { useDeviceAccess } from '@/features/hosts/hooks/use-device-access'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'

type DeviceAccessView = ReturnType<typeof useDeviceAccess>
type SetError = (error: string | null) => void
type AccessSwitch = 'on' | 'off'

async function revokeDevice(view: DeviceAccessView, device: PairedDevice, setError: SetError) {
  const confirmed = await primitiveConfirm(
    `${device.name} will be disconnected and will need a new code to connect again.`,
    {
      title: `Revoke ${device.name}?`,
      confirmLabel: 'Revoke',
      cancelLabel: 'Keep it',
      destructive: true,
    },
  )
  if (confirmed) setError(await view.revoke(device.id))
}

function useAccessSwitch(view: DeviceAccessView, setError: SetError) {
  const [draft, setDraft] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const address = draft ?? view.access?.address ?? ''

  async function switchAccess(mode: AccessSwitch) {
    setBusy(true)
    setError(null)
    const failure = await view
      .setEnabled(mode === 'on', address.trim())
      .finally(() => setBusy(false))
    setError(failure)
    if (!failure) setDraft(null)
  }

  return { address, busy, setDraft, switchAccess }
}

function usePairing(view: DeviceAccessView, setError: SetError) {
  const [minted, setMinted] = useState<Minted | null>(null)

  function newCode() {
    setMinted({ state: 'minting' })
    const settle = (next: Minted) => setMinted((cur) => (cur?.state === 'minting' ? next : cur))
    view.addDevice().then(
      (offer) => settle({ state: 'ready', offer }),
      () => settle({ state: 'failed' }),
    )
  }

  async function closeOffer() {
    setMinted(null)
    setError(await view.refreshDevices())
  }

  return { minted, newCode, closeOffer }
}

export function useDeviceConnections(hostId: string) {
  const view = useDeviceAccess(hostId)
  const [error, setError] = useState<string | null>(null)
  const accessSwitch = useAccessSwitch(view, setError)
  const pairing = usePairing(view, setError)

  return {
    view,
    error,
    ...accessSwitch,
    ...pairing,
    revoke: (device: PairedDevice) => revokeDevice(view, device, setError),
  }
}
