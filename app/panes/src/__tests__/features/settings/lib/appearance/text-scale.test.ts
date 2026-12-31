import { expect, it } from 'vitest'
import { atTextScale } from '@/features/settings/lib/appearance/text-scale'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'

it.each([
  { device: 'phone' as const, size: 'calc(16px * var(--text-scale, 1))' },
  { device: 'computer' as const, size: '16px' },
  { device: 'touchComputer' as const, size: '16px' },
])('writes a size for a $device', ({ device, size }) => {
  setDevice(device)
  expect(atTextScale('16px')).toBe(size)
})
