import { describe, expect, it, vi } from 'vitest'
import { dialogEscape } from '@/sdk/dialog/escape-dismissal'

function press(init: KeyboardEventInit) {
  const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init })
  document.body.dispatchEvent(event)
}

const escape = { key: 'Escape' }
const claim = (event: Event) => event.preventDefault()
const hold = (event: Event) => event.stopPropagation()

describe('dialogEscape', () => {
  it.each([
    ['an Escape in a dialog', 'modal:git.discard', escape, 1],
    ['another key in a dialog', 'modal:git.discard', { key: 'Enter' }, 0],
    ['an Escape of a composition', 'modal:git.discard', { ...escape, isComposing: true }, 0],
    ['the key that ends one', 'modal:git.discard', { ...escape, keyCode: 229 }, 0],
    ['an Escape in a tab', 'p1', escape, 0],
    ['an Escape in a sidebar panel', 'sidebar:git.changes', escape, 0],
  ])('asks as often as it should for %s', (_name, paneId, init, asked) => {
    const ask = vi.fn()
    dialogEscape(ask)(paneId)
    press(init)
    expect(ask).toHaveBeenCalledTimes(asked)
  })

  it.each([
    ['claims it on the window after the mount', claim],
    ['keeps it from the window', hold],
  ])('leaves alone an Escape the page %s', (_name, listener) => {
    const ask = vi.fn()
    dialogEscape(ask)('modal:git.discard')
    const target = listener === hold ? document : window
    target.addEventListener('keydown', listener)
    press(escape)
    target.removeEventListener('keydown', listener)
    expect(ask).not.toHaveBeenCalled()
    press(escape)
    expect(ask).toHaveBeenCalledTimes(1)
  })
})
