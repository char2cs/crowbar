export interface SlashCatalogItem {
  id: string
  kind: 'skill' | 'builtin' | 'command'
  label: string
  description: string
  insertText: string
  source: string
  terminal?: boolean
}
