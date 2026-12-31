import { postShellFrame } from '@/sdk/shell/post-shell-frame'

export function revealItemInFinder(path: string): void {
  postShellFrame({ kind: 'shell.reveal', path })
}
