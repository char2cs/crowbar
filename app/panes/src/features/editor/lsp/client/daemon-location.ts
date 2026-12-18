import type { LspRange } from '../convert/lsp-range'

export interface DaemonLocation {
  filePath: string
  range: LspRange
}
