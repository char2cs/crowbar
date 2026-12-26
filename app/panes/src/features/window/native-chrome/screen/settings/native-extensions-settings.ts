type Ask = { label: string; sentence: string }
type Tool = { name: string; description: string }

export type NativeExtensionsSettings = {
  hostId: string
  hostName: string
  status: 'loading' | 'ready' | 'failed'
  extensions: {
    id: string
    name: string
    identity: string
    state: { tone: 'plain' | 'success' | 'warning' | 'error' | 'pending'; text: string }
    enabled: boolean
    needsReview: boolean
    updateWaiting: boolean
    failure?: string
    permissions: { capability: string; label: string; status: string; approved: boolean }[]
    adds: string[]
    asks: Ask[]
    tools: Tool[]
    update?: { version: string; adds: string[]; asks: Ask[]; tools: Tool[]; commands: string[] }
    settings: {
      key: string
      space?: string
      section: string
      title: string
      description: string
      type: string
      value: string | number | boolean
      changed: boolean
    }[]
  }[]
}
