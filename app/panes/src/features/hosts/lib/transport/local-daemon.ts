import { IS_MOBILE } from '@/lib/bridge/platform'

export function hasLocalDaemon(): boolean {
  return !IS_MOBILE
}
