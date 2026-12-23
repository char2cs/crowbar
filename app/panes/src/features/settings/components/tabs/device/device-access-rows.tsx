import { Input } from '@/components/ui/input/input'
import { Switch } from '@/components/ui/toggle/switch'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/form/settings-control-widths'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'

interface DeviceAccessRowsProps {
  access: DeviceAccess
  instanceName: string
  remote: boolean
  busy: boolean
  address: string
  error: string | null
  onAddressChange: (address: string) => void
  onToggle: (enabled: boolean) => void
}

function AccessToggleRow({
  access,
  instanceName,
  remote,
  busy,
  onToggle,
}: Pick<DeviceAccessRowsProps, 'access' | 'instanceName' | 'remote' | 'busy' | 'onToggle'>) {
  if (remote) {
    return (
      <SettingRow
        label="Device connections"
        description={`This can only be changed on the computer ${instanceName} runs on.`}
      >
        <span className="ui-font ui-text-sm text-muted-foreground">
          {access.enabled ? 'On' : 'Off'}
        </span>
      </SettingRow>
    )
  }
  return (
    <SettingRow
      label="Allow device connections"
      description={
        access.enabled
          ? 'Devices with a code can connect while this is on.'
          : 'Off. Nothing listens until you turn this on.'
      }
    >
      <Switch
        aria-label="Allow device connections"
        size="sm"
        checked={access.enabled}
        disabled={busy}
        onCheckedChange={onToggle}
      />
    </SettingRow>
  )
}

function ListenAddressRow({
  access,
  busy,
  address,
  onAddressChange,
}: Pick<DeviceAccessRowsProps, 'access' | 'busy' | 'address' | 'onAddressChange'>) {
  return (
    <SettingRow
      label="Listen address"
      description={
        access.enabled
          ? 'Turn connections off to change it.'
          : 'Address and port. 0.0.0.0 listens on every network this computer is on.'
      }
    >
      <Input
        size="sm"
        value={access.enabled ? access.address : address}
        onChange={(e) => onAddressChange(e.target.value)}
        disabled={access.enabled || busy}
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        className={`${SETTINGS_CONTROL_WIDTHS.textWide} font-mono`}
      />
    </SettingRow>
  )
}

export function DeviceAccessRows(props: DeviceAccessRowsProps) {
  const { access, remote, error } = props
  return (
    <>
      <AccessToggleRow {...props} />

      {access.enabled && (
        <SettingRow label="Listening on">
          <span className="font-mono ui-text-sm break-all text-muted-foreground" data-selectable>
            {access.reachable.length > 0 ? access.reachable.join(', ') : access.address}
          </span>
        </SettingRow>
      )}

      {!remote && <ListenAddressRow {...props} />}

      {error && (
        <p role="alert" className="ui-font ui-text-sm px-1 text-destructive">
          {error}
        </p>
      )}
    </>
  )
}
