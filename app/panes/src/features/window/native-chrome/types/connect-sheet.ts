export interface ConnectSheet {
  open: boolean
  stage: 'address' | 'fingerprint' | 'code'
  name: string
  address: string
  code: string
  fingerprint: string
  busy: boolean
  error: string | null
}
