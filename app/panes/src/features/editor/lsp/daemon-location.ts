import type { LspRange } from './lsp-range'

export interface DaemonLocation {
  filePath: string
  range: LspRange
}
