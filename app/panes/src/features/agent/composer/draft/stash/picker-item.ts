export interface PickerItem {
  id: string
  insertText: string
  description: string
  terminal?: boolean
  kind?: 'skill' | 'builtin' | 'command'
  name?: string
  dir?: string
  isDir?: boolean
  threadId?: string
  group?: string
}
