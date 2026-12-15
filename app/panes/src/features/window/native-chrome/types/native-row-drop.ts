import type { AllowedModes } from '@/components/tree-dnd/drop-core'

export type NativeRowDrop = {
  subjectId: string
  targets: Record<string, { modes: AllowedModes; band: number }>
}
