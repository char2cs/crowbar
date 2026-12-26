import type { IdentityDto } from './identity-dto'

export interface CurrentIdentity {
  identity: IdentityDto | null
  failed: boolean
}
