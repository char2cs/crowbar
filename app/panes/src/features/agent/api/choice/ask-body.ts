export interface AskBody {
  askId: string
  event: string
  kind?: string
  toolId?: string
  toolName?: string
  title?: string
  question?: string
  mode?: string
  multi?: boolean
  options?: { id: string; kind: string; label?: string; description?: string }[]
  questions?: {
    id: string
    title?: string
    text?: string
    multi?: boolean
    options: { id: string; kind: string; label?: string; description?: string }[]
  }[]
  schema?: unknown
  detail?: string
  toolTarget?: string
  toolInput?: unknown
  toolInputTruncated?: boolean
  mcpServer?: string
  answerable: boolean
}
