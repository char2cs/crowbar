export const PAIRING_STAGE = {
  address: 'address',
  fingerprint: 'fingerprint',
  code: 'code',
} as const

export type PairingStage = (typeof PAIRING_STAGE)[keyof typeof PAIRING_STAGE]
