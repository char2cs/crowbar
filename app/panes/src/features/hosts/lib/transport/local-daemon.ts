import { shellConfig } from '@/sdk/shell/shell-config'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

export function hasLocalDaemon(): boolean {
  const config = shellConfig()
  return config === null || config.host === LOCAL_HOST_ID
}
