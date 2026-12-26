import { IS_MOBILE } from '@/lib/shell/platform'

export function hasLocalDaemon(): boolean {
  return !IS_MOBILE
}
