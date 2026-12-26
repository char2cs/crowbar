import type { Host } from '@/features/hosts/types/host'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

export const LOCAL_HOST: Host = {
  id: LOCAL_HOST_ID,
  name: 'Local',
  endpoint: '',
  pairedFingerprint: '',
  clientId: '',
}
