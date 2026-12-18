import type { MarkdownAssetInfo } from '../asset/markdown-asset-info'

export interface RichMarkdownDocument {
  scrollKey: string
  content: string | null
  write: ((text: string) => void) | null
  holdPending: (flush: () => void) => () => void
  followExternal?: (adopt: (text: string) => void) => () => void
  asset: MarkdownAssetInfo | null
  linkWorkspace: string | null
  readOnly: boolean
}
