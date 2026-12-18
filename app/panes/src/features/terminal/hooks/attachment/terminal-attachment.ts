import type { TerminalConnection } from '@/lib/terminal-connection'

export interface TerminalAttachment {
  connection: TerminalConnection | null
  created: boolean
}
