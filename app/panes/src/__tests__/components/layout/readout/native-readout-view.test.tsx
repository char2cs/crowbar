import { render } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { NativeReadoutView } from '@/components/layout/readout/native-readout-view'
import type { NativeReadout } from '@/features/window/native-chrome/types/control/native-readout'

const readout: NativeReadout = {
  lines: {
    build: 'beta 0.0.0',
    net: 'net DOWN',
    reconnects: 'rc1',
    stats: '60fps 8ms',
    netWarn: true,
  },
  net: 'down',
  hosts: [{ name: 'lab', net: 'repair' }],
}

describe('NativeReadoutView', () => {
  it('sets the shell’s resolved readout the way the desktop sets its own', () => {
    const { container } = render(<NativeReadoutView readout={readout} />)
    const texts = Array.from(container.querySelectorAll('div > span'), (el) => el.textContent)
    expect(texts).toEqual(['beta 0.0.0  net DOWN  rc1  lab repair', '60fps 8ms'])
    expect(container.querySelector('[data-net-state]')).toHaveAttribute('data-net-state', 'down')
    expect(container.querySelector('[data-host-net]')).toHaveAttribute('data-host-net', 'repair')
  })
})
