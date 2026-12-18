export interface ToolCallBody {
  toolId: string
  phase: 'pre' | 'post' | 'fail'
  name?: string
  kind?: string
  title?: string
  target?: string
  locations?: { path: string; line?: number }[]
  inputRef?: string
  resultRef?: string
  status?: string
  error?: string
  durationMs?: number
  diff?: string
  output?: string
  mcpServer?: string
  mcpTool?: string
  exitCode?: number
  interrupted?: boolean
  spawnsScope?: string
  addressesScope?: string
}
