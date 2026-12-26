import { shellConfig } from '@/sdk/shell/shell-config'

export function inShell(): boolean {
  return shellConfig() !== null
}
