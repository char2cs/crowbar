export interface DescriptorFinding {
  rule: string
  severity: 'error' | 'warning'
  path: string
  line: number
  message: string
  hint?: string
}
