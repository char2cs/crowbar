import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { TerminalKeyBar } from '@/features/terminal/components/terminal-key-bar'
import { useControlKeyStore } from '@/features/terminal/stores/control-key-store'

function mount() {
  const onSend = vi.fn()
  const view = render(<TerminalKeyBar sessionId="s" onSend={onSend} />)
  return { onSend, view }
}

const button = (name: string) => screen.getByRole('button', { name })
const key = (name: string) => fireEvent.click(button(name))

beforeEach(() => useControlKeyStore.setState({ heldFor: null }))

describe('TerminalKeyBar', () => {
  it('has the keys in one row, in order', () => {
    mount()
    expect(screen.getAllByRole('button').map((b) => b.getAttribute('aria-label'))).toEqual([
      'Escape',
      'Tab',
      'Control',
      'Arrow up',
      'Arrow down',
      'Arrow left',
      'Arrow right',
    ])
  })

  it.each([
    ['Escape', '\x1b', '\x1b'],
    ['Tab', '\t', '\t'],
    ['Arrow up', '\x1b[A', '\x1b[1;5A'],
    ['Arrow down', '\x1b[B', '\x1b[1;5B'],
    ['Arrow left', '\x1b[D', '\x1b[1;5D'],
    ['Arrow right', '\x1b[C', '\x1b[1;5C'],
  ])('%s sends its key, and with ctrl the ctrl form', (name, plain, held) => {
    const { onSend } = mount()
    key(name)
    key('Control')
    expect(button('Control')).toHaveAttribute('aria-pressed', 'true')
    key(name)
    expect(onSend.mock.calls).toEqual([[plain], [held]])
    expect(button('Control')).toHaveAttribute('aria-pressed', 'false')
  })

  it.each(['Escape', 'Control', 'Arrow up'])(
    'leaves the focus where it is when %s is tapped',
    (name) => {
      mount()
      expect(fireEvent.mouseDown(button(name))).toBe(false)
    },
  )

  it('lets ctrl go with the keys', () => {
    const { view } = mount()
    key('Control')
    view.unmount()
    expect(useControlKeyStore.getState().heldFor).toBeNull()
  })
})
