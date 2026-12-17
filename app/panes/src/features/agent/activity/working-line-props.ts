import type { ToolItem } from '@/features/agent/stores/lib/transcript-items'

interface OpenWork {
  chatId: string
  id: string
  members: string[]
  earlier?: string[]
}

export interface WorkingLineProps {
  working: boolean
  since?: string
  compacting?: boolean
  asking?: boolean
  stopping?: boolean
  activeTodo?: string
  activeTool?: ToolItem
  agents?: number
  reasoning?: string
  streaming?: boolean
  connecting?: string
  openWork?: OpenWork
}
