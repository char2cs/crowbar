export interface LspServerStatus {
  languageId?: string
  command?: string
  state: 'unsupported' | 'notInstalled' | 'stopped' | 'running'
}
