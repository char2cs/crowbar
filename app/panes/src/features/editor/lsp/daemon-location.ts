import type { LspRange } from './conversion/lsp-range'

export interface DaemonLocation {
  filePath: string
  range: LspRange
}
