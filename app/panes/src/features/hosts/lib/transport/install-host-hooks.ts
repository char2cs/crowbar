import { hostFailureWords } from '@/features/hosts/lib/host-failure-notice'
import { reportHostFailure } from '@/features/hosts/lib/host-failures'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { persistedThread } from '@/features/hosts/lib/placement/host-placements'
import {
  followSavedHosts,
  hasPairedRemote,
  useHostConfigStore,
} from '@/features/hosts/host-config-store'
import { getHostRuntime, subscribeHostStatuses } from '@/features/hosts/host-runtime-registry'
import { registerHostFailureReporting } from '@/lib/errors/host-failure-reporting'
import { registerHostSources } from '@/lib/host/host-sources'

export function installHostHooks(): void {
  followSavedHosts()
  registerHostSources({
    hostIds: () => useHostConfigStore.getState().hosts.map((host) => host.id),
    hasPairedRemote: () => hasPairedRemote(useHostConfigStore.getState()),
    hasLocalDaemon: () => hasLocalDaemon(),
    statusOf: (hostId) => getHostRuntime(hostId)?.getState().status,
    subscribeHosts: (onChange) => useHostConfigStore.subscribe(() => onChange()),
    subscribeStatuses: (onChange) => subscribeHostStatuses(onChange),
    recalledThread: persistedThread,
  })
  registerHostFailureReporting({
    words: (error) => hostFailureWords(error),
    note: (error) => reportHostFailure(error),
  })
}
