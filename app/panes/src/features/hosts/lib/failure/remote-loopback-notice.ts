import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { onRemoteLoopbackRefused } from '@/lib/workspace/workspace-link'

const UNNAMED_HOST = 'its workspace’s host'

function noticeRemoteLoopback(hostId: string | null): void {
  const name = useHostConfigStore.getState().hosts.find((host) => host.id === hostId)?.name
  toast.info(
    `This link is on ${name ?? UNNAMED_HOST}, not this computer — forward the port with ssh -L to open it here`,
  )
}

export function installRemoteLoopbackNotice(): void {
  onRemoteLoopbackRefused(noticeRemoteLoopback)
}
