import { bindHostDirectory } from '@/core/stream/host-directory'
import { bindHostPorts } from '@/core/stream/host-ports'
import { bindAppearanceCache, type AppearanceCache } from '@/extensions/appearance-cache'
import { onHostRemoved, useHostConfigStore } from '@/features/hosts/host-config-store'
import { installHostHooks } from '@/features/hosts/lib/transport/install-host-hooks'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'
import {
  applyBootstrapAppearance,
  DEFAULT_APPEARANCE_BOOTSTRAP_CACHE,
  readAppearanceBootstrapCache,
  writeAppearanceBootstrapCache,
} from '@/features/settings/lib/appearance/appearance-bootstrap'

function adoptTheme(theme: Parameters<AppearanceCache['adopt']>[0]): void {
  const cache = readAppearanceBootstrapCache() ?? DEFAULT_APPEARANCE_BOOTSTRAP_CACHE
  const next = { ...cache, ...theme }
  writeAppearanceBootstrapCache(next)
  applyBootstrapAppearance(next)
}

export function bindCore(): void {
  installHostHooks()
  bindHostDirectory({
    hosts: () => useHostConfigStore.getState().hosts,
    subscribe: (onChange) => useHostConfigStore.subscribe(() => onChange()),
    onRemoved: onHostRemoved,
  })
  bindHostPorts(hostPorts)
  bindAppearanceCache({ adopt: adoptTheme })
}
