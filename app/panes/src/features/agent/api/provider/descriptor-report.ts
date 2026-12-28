import type { DescriptorFinding } from '@/features/agent/api/provider/descriptor-finding'

export interface DescriptorReport {
  id: string
  source?: string
  findings: DescriptorFinding[]
  fellBack?: boolean
  custom?: boolean
}

export function isBlockedCustom(report: DescriptorReport): boolean {
  return report.custom === true && report.findings.some((f) => f.severity === 'error')
}
