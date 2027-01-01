import { isPhone } from '@/lib/shell/platform'

export const TEXT_SCALE = '--text-scale'

export function atTextScale(size: string): string {
  return isPhone() ? `calc(${size} * var(${TEXT_SCALE}, 1))` : size
}
