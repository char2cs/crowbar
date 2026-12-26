import type { CodeLine } from '@/features/agent/composer/code/code-line'

export interface RequestView {
  server?: string
  head?: string
  code: CodeLine[]
  markdown?: string
  note?: string
  shell?: boolean
}
