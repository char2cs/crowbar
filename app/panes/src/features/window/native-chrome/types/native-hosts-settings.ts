import type { HostDotState } from '@/features/hosts/types'

export type NativeHostsSettings = {
  hosts: { id: string; name: string; endpoint: string; state: HostDotState }[]
  revoking: string[]
  shownHost: string | null
}
