import { describe, expect, it } from 'vitest'
import {
  isBlockedCustom,
  type DescriptorReport,
} from '@/features/agent/api/provider/descriptor-report'

const finding = (severity: 'error' | 'warning') => ({
  rule: 'r',
  severity,
  path: '',
  line: 0,
  message: 'm',
})

describe('isBlockedCustom', () => {
  it.each<[string, Partial<DescriptorReport>, boolean]>([
    ['a custom descriptor with an error', { custom: true, findings: [finding('error')] }, true],
    ['a custom descriptor with a warning', { custom: true, findings: [finding('warning')] }, false],
    ['a shipped descriptor with an error', { findings: [finding('error')] }, false],
    ['a clean custom descriptor', { custom: true }, false],
  ])('judges %s', (_name, report, blocked) => {
    expect(isBlockedCustom({ id: 'mine', findings: [], ...report })).toBe(blocked)
  })
})
