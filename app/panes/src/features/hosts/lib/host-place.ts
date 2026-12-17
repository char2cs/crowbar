import { LOCAL_HOST } from '@/features/hosts/types/local-host'

export const HOST_PLACE_LOCAL = 'local'

export function hostPlace(hostId: string): typeof HOST_PLACE_LOCAL | 'remote' {
  return hostId === LOCAL_HOST.id ? HOST_PLACE_LOCAL : 'remote'
}
