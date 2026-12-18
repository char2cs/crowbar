import type { CodeLine } from '@/features/agent/composer/code/code-line'

export interface FoldedCode {
  lines: CodeLine[]
  moreLines: number
  moreChars: number
}
