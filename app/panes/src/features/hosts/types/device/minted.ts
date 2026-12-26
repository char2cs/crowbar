import type { PairingOffer } from '@/features/hosts/types/device/pairing-offer'

export type Minted =
  { state: 'minting' } | { state: 'failed' } | { state: 'ready'; offer: PairingOffer }
