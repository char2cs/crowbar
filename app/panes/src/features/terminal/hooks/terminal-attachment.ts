import type { TerminalConnection } from '@/lib/terminal/terminal-connection'

export interface TerminalAttachment {
  connection: TerminalConnection | null
  created: boolean
}
