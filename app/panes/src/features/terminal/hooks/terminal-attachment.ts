import type { TerminalConnection } from '@/lib/crowbar-bridge'

export interface TerminalAttachment {
  connection: TerminalConnection | null
  created: boolean
}
