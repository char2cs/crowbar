import type { Dispatch } from 'react'
import type { PairingPending } from '@/features/hosts/types/pairing/pairing-pending'

export interface PairingFlowOptions {
  onPaired: Dispatch<string>
  pending: PairingPending
  onPendingChange: Dispatch<PairingPending>
}
