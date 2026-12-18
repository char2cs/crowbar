import { hostFailureWords } from '@/features/hosts/lib/failure/host-failure-notice'
import { reportHostFailure } from '@/features/hosts/lib/failure/host-failures'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { hasPairedRemote, useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import {
  getHostRuntime,
  subscribeHostStatuses,
} from '@/features/hosts/stores/host-runtime-registry'
import { registerHostFailureReporting } from '@/lib/errors/host-failure-reporting'
import { registerHostSources } from '@/lib/host/host-sources'

export function installHostHooks(): void {
  registerHostSources({
    hostIds: () => useHostConfigStore.getState().hosts.map((host) => host.id),
    hasPairedRemote: () => hasPairedRemote(useHostConfigStore.getState()),
    hasLocalDaemon: () => hasLocalDaemon(),
    statusOf: (hostId) => getHostRuntime(hostId)?.getState().status,
    subscribeHosts: (onChange) => useHostConfigStore.subscribe(() => onChange()),
    subscribeStatuses: (onChange) => subscribeHostStatuses(onChange),
  })
  registerHostFailureReporting({
    words: (error) => hostFailureWords(error),
    note: (error) => reportHostFailure(error),
  })
}
