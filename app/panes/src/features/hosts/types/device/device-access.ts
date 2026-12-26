export interface DeviceAccess {
  enabled: boolean
  address: string
  reachable: string[]
  fingerprint: string
  error?: string
}
