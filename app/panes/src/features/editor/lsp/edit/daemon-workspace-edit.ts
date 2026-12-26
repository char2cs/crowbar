import type { TextEdit } from 'vscode-languageserver-types'

export interface DaemonWorkspaceEdit {
  changes?: Record<string, TextEdit[]>
  documentChanges?: Array<{ textDocument: { uri: string }; edits: TextEdit[] } | unknown>
}
