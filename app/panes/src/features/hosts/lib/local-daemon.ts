import { IS_MOBILE } from '@/lib/platform'

export function hasLocalDaemon(): boolean {
  return !IS_MOBILE
}
