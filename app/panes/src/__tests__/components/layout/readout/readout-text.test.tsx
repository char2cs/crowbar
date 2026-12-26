import { render } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { ReadoutText } from '@/components/layout/readout/readout-text'

const lines = {
  build: 'dev',
  net: 'net ok',
  reconnects: '',
  stats: '60fps',
  netWarn: false,
}

describe('ReadoutText', () => {
  it.each([
    { reconnects: '', first: 'dev  net ok  lab' },
    { reconnects: 'rc2', first: 'dev  net ok  rc2  lab' },
  ])(
    'joins build, net, reconnects "$reconnects" and hosts on the first line',
    ({ reconnects, first }) => {
      const { container } = render(
        <ReadoutText lines={{ ...lines, reconnects }} net="ok" hosts="  lab" />,
      )
      const texts = Array.from(container.querySelectorAll(':scope > span'), (el) => el.textContent)
      expect(texts).toEqual([first, '60fps'])
    },
  )

  it('tags the net segment with its state', () => {
    const { container } = render(<ReadoutText lines={lines} net="reconnecting" hosts={null} />)
    expect(container.querySelector('[data-net-state]')).toHaveAttribute(
      'data-net-state',
      'reconnecting',
    )
  })
})
