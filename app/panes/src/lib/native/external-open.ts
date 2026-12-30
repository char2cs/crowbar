import { postShellFrame } from '@/sdk/shell/post-shell-frame'

const OPENABLE = /^(?:https?:\/\/|mailto:|tel:)\S/i

export async function openExternalUrl(url: string): Promise<void> {
  if (!OPENABLE.test(url)) throw new Error(`not a web, mail or phone link: ${url}`)
  if (postShellFrame({ kind: 'shell.openExternal', url })) return
  window.open(url, '_blank', 'noopener,noreferrer')
}
