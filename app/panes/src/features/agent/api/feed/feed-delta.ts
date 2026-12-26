export interface FeedDelta {
  id: string
  turnId: string
  scope?: string
  stream: 'answer' | 'reasoning' | 'tool_output' | 'diff'
  n: number
  text: string
  replace?: boolean
}
