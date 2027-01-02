import { openDockPage } from '../lib/dock-page.mjs'
import { assertEqual } from '../lib/wait.mjs'

const FULL_HEIGHT = 874
const HEIGHT_OVER_KEYBOARD = 420

const show = ({ name, height, keyboard }) => {
  const root = document.documentElement
  Object.defineProperty(navigator, 'userAgent', {
    value: 'iPhone',
    configurable: true,
  })
  root.dataset.platform = 'ios'
  root.toggleAttribute('data-keyboard', keyboard)
  root.style.setProperty('--visible-height', `${height}px`)
  window.dockPage.showShape(name)
  return true
}

const focusField = (lines) => {
  const field = document.querySelector('#dock-page [role="textbox"]')
  const row = document.querySelector('#dock-page [data-testid="agent-queued-tray"] li')
  if (!field || !row) return false
  field.focus()
  const drawn =
    field.getBoundingClientRect().height / parseFloat(getComputedStyle(field).lineHeight)
  return document.activeElement === field && Math.round(drawn) === lines
}

const measure = () => {
  const page = document.getElementById('dock-page')
  const row = [...page.querySelectorAll('[data-testid="agent-queued-tray"] li')].at(-1)
  const box = page.querySelector('.pill').getBoundingClientRect()
  const isReached = (button) => {
    const { left, top, width, height } = button.getBoundingClientRect()
    return button.contains(document.elementFromPoint(left + width / 2, top + height / 2))
  }
  return {
    isAboveTheBox: row.getBoundingClientRect().bottom <= box.top + 0.5,
    reached: [...row.querySelectorAll('button')].filter(isReached).map((b) => b.ariaLabel),
  }
}

export async function checkQueuedRow(d) {
  await openDockPage(d)
  for (const [name, lines] of Object.entries({
    'one line': 1,
    'four lines': 4,
  })) {
    for (const keyboard of [false, true]) {
      const height = keyboard ? HEIGHT_OVER_KEYBOARD : FULL_HEIGHT
      await d.eval(show, { name, height, keyboard })
      await d.until(`${name} in the field with the focus`, focusField, lines)
      assertEqual(
        JSON.stringify(await d.eval(measure)),
        JSON.stringify({
          isAboveTheBox: true,
          reached: ['Edit queued message', 'Remove queued message'],
        }),
        `the queued row over ${name}, keyboard ${keyboard ? 'up' : 'down'}`,
      )
    }
  }
}

export default {
  name: 'dock-keyboard',
  run: ({ d }) => checkQueuedRow(d),
}
