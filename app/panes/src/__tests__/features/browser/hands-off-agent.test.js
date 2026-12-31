import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { domAgentBody } from '@/__tests__/__fixtures__/browser/dom-agent.js'
import { required } from '@/__tests__/__fixtures__/required'

const { document, window, Element, MouseEvent } = globalThis
const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor

const PRESSES = ['mousedown', 'click']
const ASKS = ['requestFullscreen', 'requestPointerLock']

const run = (op, args = {}) => new AsyncFunction(domAgentBody(op, args))()

async function acts(op) {
  const ref = required((await run('snapshot')).match(/"Pick" \[(e\d+)\]/)?.[1])
  document.querySelector('[aria-label="Pick"]')?.focus()
  return run(op, { ref, key: 'Enter' })
}

describe('what an agent does in a page', () => {
  const opened = vi.fn()
  const fileField = () => Object.assign(document.createElement('input'), { type: 'file' })

  const watch = (event) => {
    const el = event.target
    const opens = { mousedown: el.tagName === 'SELECT', click: el.type !== 'submit' }
    if (opens[event.type] && !event.defaultPrevented) opened(el.type)
  }

  function pageWith(html, onClick) {
    document.body.innerHTML = html
    if (onClick) document.querySelector('button')?.addEventListener('click', onClick)
  }

  beforeEach(() => {
    opened.mockReset()
    vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    for (const ask of ASKS) {
      Object.assign(Element.prototype, { [ask]: () => Promise.resolve(opened(ask)) })
    }
    Object.assign(window, { print: () => opened('print') })
    Reflect.deleteProperty(window, Symbol.for('crowbar.handsOff'))
    for (const type of PRESSES) window.addEventListener(type, watch)
  })

  afterEach(() => {
    for (const type of PRESSES) window.removeEventListener(type, watch)
    for (const ask of ASKS) Reflect.deleteProperty(Element.prototype, ask)
    vi.restoreAllMocks()
  })

  it.each([
    ['a file field', '<input type="file" aria-label="Pick">'],
    ['a colour field', '<input type="color" aria-label="Pick">'],
    ['a list', '<select aria-label="Pick"><option>a</option></select>'],
    ['suggestions', '<input aria-label="Pick" list="l"><datalist id="l"></datalist>'],
  ])('opens nothing over the user from %s', async (_case, html) => {
    pageWith(html)
    if (html.startsWith('<select')) window.removeEventListener('click', watch)
    expect(await acts('click')).toContain('stayed shut')
    expect(opened).not.toHaveBeenCalled()
  })

  it.each([
    ['a file field in it', () => document.querySelector('input')?.click()],
    ['a file field it never shows', () => fileField().click()],
    ['the printer', () => window.print()],
    ['the whole screen', () => void document.body.requestFullscreen().catch(() => {})],
    ['the pointer', () => void document.body.requestPointerLock().catch(() => {})],
  ])('never gives the page %s', async (_case, asks) => {
    for (const op of ['click', 'press_key']) {
      pageWith('<button aria-label="Pick">x</button><input type="file" hidden>', asks)
      expect(await acts(op)).toContain('only the user can')
    }
    expect(opened).not.toHaveBeenCalled()
  })

  it('keeps shut what the page opens later, whatever the page itself presses', async () => {
    pageWith('<button aria-label="Pick">x</button><input type="file" hidden>')
    await acts('click')
    document.querySelector('input')?.click()
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    window.print()
    expect(opened).not.toHaveBeenCalled()
  })
})
