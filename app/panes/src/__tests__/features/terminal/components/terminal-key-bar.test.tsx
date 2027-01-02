import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { TerminalKeyBar } from '@/features/terminal/components/terminal-key-bar'

function mount() {
  const onSend = vi.fn()
  render(<TerminalKeyBar onSend={onSend} />)
  return onSend
}

const key = (name: RegExp) => fireEvent.click(screen.getByRole('button', { name }))

describe('TerminalKeyBar', () => {
  it.each([
    [/^escape$/i, '\x1b'],
    [/^tab$/i, '\t'],
    [/^arrow up$/i, '\x1b[A'],
    [/^arrow down$/i, '\x1b[B'],
    [/^arrow right$/i, '\x1b[C'],
    [/^arrow left$/i, '\x1b[D'],
  ])('%s sends its key', (name, bytes) => {
    const onSend = mount()
    key(name)
    expect(onSend).toHaveBeenCalledExactlyOnceWith(bytes)
  })

  it.each([
    ['a typed line followed by Return', 'ls -la', 'ls -la\r'],
    ['a bare Return for an empty line', '', '\r'],
  ])('sends %s and clears the field', (_case, typed, bytes) => {
    const onSend = mount()
    const field = screen.getByRole('textbox', { name: /terminal input/i })
    fireEvent.change(field, { target: { value: typed } })
    fireEvent.submit(field)
    expect(onSend).toHaveBeenCalledExactlyOnceWith(bytes)
    expect(field).toHaveValue('')
  })

  it('opens the field for a tap just beside it', async () => {
    mount()
    const field = screen.getByRole('textbox', { name: /terminal input/i })
    await userEvent.click(field.closest('label') ?? document.body)
    expect(field).toHaveFocus()
  })

  it('turns the next character into its Ctrl chord, once', () => {
    const onSend = mount()
    const ctrl = screen.getByRole('button', { name: /^control$/i })
    fireEvent.click(ctrl)
    expect(ctrl).toHaveAttribute('aria-pressed', 'true')
    const field = screen.getByRole('textbox', { name: /terminal input/i })
    fireEvent.change(field, { target: { value: 'c' } })
    expect(onSend).toHaveBeenCalledExactlyOnceWith('\x03')
    expect(field).toHaveValue('')
    expect(ctrl).toHaveAttribute('aria-pressed', 'false')
  })

  it('gives the shell the typed line before a key that acts on it', () => {
    const onSend = mount()
    const field = screen.getByRole('textbox', { name: /terminal input/i })
    fireEvent.change(field, { target: { value: 'cd sr' } })
    expect(fireEvent.keyDown(field, { key: 'Tab' })).toBe(false)
    expect(onSend).toHaveBeenCalledExactlyOnceWith('cd sr\t')
    expect(field).toHaveValue('')
  })

  it('leaves a letter to the field', () => {
    const onSend = mount()
    const field = screen.getByRole('textbox', { name: /terminal input/i })
    expect(fireEvent.keyDown(field, { key: 'a', code: 'KeyA' })).toBe(true)
    expect(onSend).not.toHaveBeenCalled()
  })
})
