import { isTauri } from '@/lib/native/tauri-runtime'
import { registerRemoteHost } from '@/lib/host/remote/remote-host-commands'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'

function memoizeAsync(task: () => Promise<void>): () => Promise<void> {
  let cached: Promise<void> | undefined
  return () => (cached ??= task())
}

async function registerSavedHosts(): Promise<void> {
  if (!isTauri()) return
  const { hosts } = useHostConfigStore.getState()
  await Promise.all(
    hosts.map((host) =>
      registerRemoteHost(host.id, host.endpoint).catch((err: unknown) => {
        console.error(`the desktop proxy refused host "${host.id}"`, err)
      }),
    ),
  )
}

export const hostsRegistered = memoizeAsync(registerSavedHosts)
