import { DeviceMobile, Trash } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'

const SECONDARY = 'ui-font ui-text-sm truncate text-muted-foreground'

const day = (iso: string) =>
  new Date(iso).toLocaleDateString([], { year: 'numeric', month: 'short', day: 'numeric' })

function pairedDetail(device: PairedDevice) {
  const paired = `Paired ${day(device.pairedAt)}`
  return device.lastSeen ? `${paired} · Last seen ${day(device.lastSeen)}` : paired
}

interface DeviceRowProps {
  device: PairedDevice
  isThisComputer: boolean
  onRevoke: (device: PairedDevice) => void
}

export function DeviceRow({ device, isThisComputer, onRevoke }: DeviceRowProps) {
  return (
    <div
      data-testid="device-row"
      className="flex items-center gap-3 rounded-lg px-1 py-2 transition-colors hover:bg-muted/50"
    >
      <DeviceMobile className="size-4 shrink-0 text-muted-foreground" />
      <div className="min-w-0 flex-1">
        <div className="ui-font ui-text-sm truncate text-foreground">{device.name}</div>
        <div className={SECONDARY}>{isThisComputer ? 'This computer' : pairedDetail(device)}</div>
      </div>
      {!isThisComputer && (
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={`Revoke ${device.name}`}
          tooltip={`Revoke ${device.name}`}
          className="text-muted-foreground hover:text-destructive"
          onClick={() => onRevoke(device)}
        >
          <Trash />
        </Button>
      )}
    </div>
  )
}
