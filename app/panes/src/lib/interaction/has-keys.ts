import { hasDeviceTrait } from '@/lib/shell/device-traits'
import { isPhone } from '@/lib/shell/platform'

export function hasKeys(): boolean {
  return !isPhone() || hasDeviceTrait('hardwareKeyboard')
}
