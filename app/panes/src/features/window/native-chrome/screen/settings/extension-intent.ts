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
      value?: string | number | boolean
    }
