import { Plus } from '@phosphor-icons/react'
import { AddDeviceDialog } from '@/features/hosts/components/dialog/add-device-dialog'
import { type Minted } from '@/features/hosts/types/device/minted'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import Section from '@/features/settings/components/row/settings-section'
import { DeviceRow } from '@/features/settings/components/tabs/device/device-row'
import { SettingActionButton } from '@/features/settings/components/tabs/control/setting-action-button'

interface PairedDevicesSectionProps {
  access: DeviceAccess
  devices: PairedDevice[]
  thisComputerId: string | undefined
  remote: boolean
  minted: Minted | null
  onRevoke: (device: PairedDevice) => void
  onNewCode: () => void
  onCloseOffer: () => void
}

const PAIRING_HINTS = {
  enabled: 'Shows a one-time code to enter on the device.',
  remoteOff: 'Device connections are off on that computer.',
  localOff: 'Turn on device connections first.',
}

function DeviceList({
  devices,
  thisComputerId,
  onRevoke,
}: Pick<PairedDevicesSectionProps, 'devices' | 'thisComputerId' | 'onRevoke'>) {
  if (devices.length === 0) {
    return (
      <p className="ui-font ui-text-sm px-1 py-2 text-muted-foreground">No devices paired yet.</p>
    )
  }
  return (
    <div className="space-y-1">
      {devices.map((device) => (
        <DeviceRow
          key={device.id}
          device={device}
          isThisComputer={device.id === thisComputerId}
          onRevoke={onRevoke}
        />
      ))}
    </div>
  )
}

export function PairedDevicesSection(props: PairedDevicesSectionProps) {
  const { access, remote, minted, onNewCode, onCloseOffer } = props
  const disabledHint = remote ? PAIRING_HINTS.remoteOff : PAIRING_HINTS.localOff
  return (
    <Section title="Paired devices">
      <DeviceList {...props} />
      <SettingRow
        label="Pairing"
        description={access.enabled ? PAIRING_HINTS.enabled : disabledHint}
      >
        <SettingActionButton
          ariaLabel="Add a device"
          disabled={!access.enabled}
          onClick={onNewCode}
        >
          <Plus />
          Add a device
        </SettingActionButton>
      </SettingRow>
      <AddDeviceDialog minted={minted} onNewCode={onNewCode} onClose={onCloseOffer} />
    </Section>
  )
}
