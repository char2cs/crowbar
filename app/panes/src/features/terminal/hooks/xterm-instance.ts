import type { Terminal } from '@xterm/xterm'
import type { TerminalAddons } from './terminal-addons'

export interface XtermInstance {
  terminal: Terminal | null
  addons: TerminalAddons | null
}
