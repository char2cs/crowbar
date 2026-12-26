import type { Terminal } from '@xterm/xterm'
import type { TerminalAddons } from '../../hooks/addon/terminal-addons'

export interface MountedXterm {
  terminal: Terminal
  addons: TerminalAddons
  dispose(): void
}
