import type { EditorTabBase } from './editor-tab-base'

export interface TerminalContent extends EditorTabBase {
  type: 'terminal'
  sessionId: string
  initialCommand?: string
  workingDirectory?: string
}
