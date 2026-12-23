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
    asks: { label: string; sentence: string }[]
    tools: { name: string; description: string }[]
  }[]
}
