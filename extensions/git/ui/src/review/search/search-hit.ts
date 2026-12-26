export interface SearchHit {
  path: string
  side: 'old' | 'new'
  lineNumber: number
  preview: string
}
