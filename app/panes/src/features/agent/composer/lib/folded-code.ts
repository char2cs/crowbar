import type { CodeLine } from '@/features/agent/composer/lib/code-line'

export interface FoldedCode {
  lines: CodeLine[]
  moreLines: number
  moreChars: number
}
