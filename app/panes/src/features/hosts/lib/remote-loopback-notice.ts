import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { toast } from '@/features/window/stores/toast-store'

const UNNAMED_HOST = 'its workspace’s host'

export function noticeRemoteLoopback(hostId: string): void {
  const name = useHostConfigStore.getState().hosts.find((host) => host.id === hostId)?.name
  toast.info(
    `This link is on ${name ?? UNNAMED_HOST}, not this computer — forward the port with ssh -L to open it here`,
  )
}
