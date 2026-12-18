export interface LineRequest {
  path: string
  lineNumber: number
  side: 'old' | 'new'
  nonce: number
}
