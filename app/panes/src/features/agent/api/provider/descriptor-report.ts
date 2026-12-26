import type { DescriptorFinding } from '@/features/agent/api/provider/descriptor-finding'

export interface DescriptorReport {
  id: string
  source?: string
  findings: DescriptorFinding[]
  fellBack?: boolean
}
