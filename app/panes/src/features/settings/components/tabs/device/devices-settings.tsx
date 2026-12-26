import { useState } from 'react'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingSelect } from '@/features/settings/components/form/setting-select'
import Section from '@/features/settings/components/form/settings-section'
import { DeviceAccessRows } from '@/features/settings/components/tabs/device/device-access-rows'
import { PairedDevicesSection } from '@/features/settings/components/tabs/device/paired-devices-section'
import { SettingActionButton } from '@/features/settings/components/tabs/setting-action-button'
import { useDeviceConnections } from '@/features/settings/hooks/device/use-device-connections'
import { useHostView } from '@/features/hosts/hooks/use-host-status'
import { sidebarHostIds } from '@/features/hosts/lib/placement/host-filter'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'

const THIS_INSTANCE = 'this instance'

function DevicesHeader({ name }: { name: string | null | undefined }) {
  return (
    <div className="mb-2 px-1 py-1.5">
      <h3 className="font-heading text-[length:calc(32px*var(--app-ui-scale))] text-foreground">
        Devices
      </h3>
      <p className="ui-font ui-text-sm text-muted-foreground">
        Let a phone or another computer connect to {name ?? THIS_INSTANCE}. Each device pairs once
        with a code and can be revoked here.
      </p>
    </div>
  )
}

function LoadFailure({ why, onRetry }: { why: string; onRetry: () => void }) {
  return (
    <div
      role="alert"
      className="ui-font ui-text-sm flex items-center gap-2 px-1 py-2 text-destructive"
    >
      <span className="min-w-0 flex-1" data-selectable>
        {why}
      </span>
      <SettingActionButton onClick={onRetry}>Try again</SettingActionButton>
    </div>
  )
}

interface HostChoice {
  hostId: string
  hostIds: string[]
  hostOptions: { value: string; label: string }[]
  paired: ReturnType<typeof useHostConfigStore.getState>['hosts']
  setChosen: (id: string) => void
}

function useHostChoice(): HostChoice {
  const paired = useHostConfigStore((s) => s.hosts)
  const hostIds = sidebarHostIds(paired)
  const [chosen, setChosen] = useState<string | null>(null)
  const hostId = chosen && hostIds.includes(chosen) ? chosen : LOCAL_HOST.id
  const hostOptions = hostIds.map((id) => ({
    value: id,
    label: id === LOCAL_HOST.id ? LOCAL_HOST.name : (paired.find((h) => h.id === id)?.name ?? id),
  }))
  return { hostId, hostIds, hostOptions, paired, setChosen }
}

function InstanceRow({ choice }: { choice: HostChoice }) {
  return (
    <SettingRow label="Instance" description="Which Crowbar these settings apply to">
      <SettingSelect
        options={choice.hostOptions}
        value={choice.hostId}
        width="wide"
        onValueChange={(next) => next && choice.setChosen(next)}
      />
    </SettingRow>
  )
}

type DeviceConnections = ReturnType<typeof useDeviceConnections>

interface ConnectionsSectionProps {
  choice: HostChoice
  connections: DeviceConnections
  name: string | undefined
}

function ConnectionsSection({ choice, connections, name }: ConnectionsSectionProps) {
  const { view } = connections
  const { access } = view
  const ready = view.load.status === 'ready' && access

  return (
    <Section title="Device connections">
      {choice.hostIds.length > 1 && <InstanceRow choice={choice} />}

      {view.load.status === 'failed' && <LoadFailure why={view.load.why} onRetry={view.retry} />}

      {ready && (
        <DeviceAccessRows
          access={access}
          instanceName={name ?? THIS_INSTANCE}
          remote={choice.hostId !== LOCAL_HOST.id}
          busy={connections.busy}
          address={connections.address}
          error={connections.error}
          onAddressChange={connections.setDraft}
          onToggle={(next) => void connections.switchAccess(next ? 'on' : 'off')}
        />
      )}
    </Section>
  )
}

export function DevicesSettings() {
  const choice = useHostChoice()
  const { hostId, paired } = choice
  const { name } = useHostView(hostId)
  const connections = useDeviceConnections(hostId)
  const { view } = connections
  const { access } = view
  const ready = view.load.status === 'ready' && access

  return (
    <div className="space-y-4">
      <DevicesHeader name={name} />

      <div>
        <ConnectionsSection choice={choice} connections={connections} name={name} />
      </div>

      {ready && (
        <PairedDevicesSection
          access={access}
          devices={view.devices}
          thisComputerId={paired.find((h) => h.id === hostId)?.clientId}
          remote={hostId !== LOCAL_HOST.id}
          minted={connections.minted}
          onRevoke={(device) => void connections.revoke(device)}
          onNewCode={connections.newCode}
          onCloseOffer={() => void connections.closeOffer()}
        />
      )}
    </div>
  )
}
