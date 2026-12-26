import type { Dispatch } from 'react'
import type { CodeOutcome } from '@/features/hosts/types/device/code-outcome'
import type { PairingPending } from '@/features/hosts/types/pairing/pairing-pending'
import type { PairingStage } from '@/features/hosts/types/pairing/pairing-stage'

export interface PairingFlow {
  stage: PairingStage
  name: string
  address: string
  fingerprint: string
  code: string
  turnedAway: boolean
  error: string | null
  pending: PairingPending
  setName: Dispatch<string>
  setAddress: Dispatch<string>
  setCode: Dispatch<string>
  refuseCode: Dispatch<string>
  submitAddress(fields?: { name: string; address: string }): Promise<void>
  confirmFingerprint: VoidFunction
  back: VoidFunction
  submitCode(code?: string): Promise<CodeOutcome>
}
