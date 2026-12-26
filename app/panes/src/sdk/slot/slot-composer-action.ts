export interface SlotComposerAction {
  extensionId: string
  id: string
  label: string
  icon?: string
  tooltip?: string
  enabled: boolean
  checked?: boolean
  params?: Record<string, string>
}
