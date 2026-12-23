import { bindHostDirectory } from '@/core/stream/host-directory'
import { bindHostPorts } from '@/core/stream/host-ports'
import { bindAppearanceCache } from '@/extensions/appearance-cache'
import { onHostRemoved, useHostConfigStore } from '@/features/hosts/host-config-store'
import { installHostHooks } from '@/features/hosts/lib/transport/install-host-hooks'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'
import { adoptThemeForBootstrap } from '@/features/settings/lib/appearance/appearance-bootstrap'

export function bindCore(): void {
  installHostHooks()
  bindHostDirectory({
    hosts: () => useHostConfigStore.getState().hosts,
    subscribe: (onChange) => useHostConfigStore.subscribe(() => onChange()),
    onRemoved: onHostRemoved,
  })
  bindHostPorts(hostPorts)
  bindAppearanceCache({ adopt: adoptThemeForBootstrap })
}
