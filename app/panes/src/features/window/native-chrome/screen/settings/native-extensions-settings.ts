type Ask = { label: string; sentence: string }
type Tool = { name: string; description: string }

export type ExtensionSettingValue = string | number | boolean

export type ExtensionIntent =
  | { type: 'setExtensionEnabled'; id: string; enabled: boolean }
  | { type: 'approveGrant'; extension: string; capability: string }
  | { type: 'revokeGrant'; extension: string; capability: string }
  | { type: 'acceptUpdate'; id: string }
  | {
      type: 'setExtensionSetting'
      extension: string
      key: string
      space?: string
      value?: ExtensionSettingValue
    }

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
      value: ExtensionSettingValue
      changed: boolean
    }[]
  }[]
}
