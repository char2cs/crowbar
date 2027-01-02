import { openDockPage } from '../lib/dock-page.mjs'
import { assertEqual } from '../lib/wait.mjs'

const MESSAGE = 'and then the tests'
const TYPED = 'my own words'
const KINDS = {
  'chat queued': { edit: 'Edit queued message', remove: 'Remove queued message' },
  'chat paused': { edit: 'Edit queued message', remove: 'Remove queued message' },
  'chat unanswered': { edit: 'Edit unanswered message', remove: 'Remove unanswered message' },
  'chat failed': { edit: 'Edit prompt' },
}

const bePhone = () => {
  Object.defineProperty(navigator, 'userAgent', { value: 'iPhone', configurable: true })
  document.documentElement.dataset.platform = 'ios'
  return true
}

const standAlone = (text) => {
  window.WebSocket = class extends EventTarget {
    readyState = 0
    send() {}
    close() {}
  }
  const ask = window.fetch
  window.fetch = async (url, options) => {
    if (!/\/prompts\/q1\/(unqueue|retract)/.test(String(url?.url ?? url))) return ask(url, options)
    await new Promise((resolve) => (window.answerNow = resolve))
    window.answerNow = undefined
    requestAnimationFrame(() => requestAnimationFrame(() => (window.isAnswered = true)))
    return new Response(JSON.stringify({ success: true, data: { state: 'retracted', text } }), {
      headers: { 'content-type': 'application/json' },
    })
  }
  return true
}

const show = (name) => {
  localStorage.clear()
  window.dockPage.showShape(name)
  return true
}

const placeOf = (label) => {
  const page = document.getElementById('dock-page')
  const field = page.querySelector('[role="textbox"]')
  const target = label ? page.querySelector(`[aria-label="${label}"]`) : field
  if (!field || !target) return null
  const { left, top, width, height } = target.getBoundingClientRect()
  const at = { x: left + width / 2, y: top + height / 2 }
  return target.contains(document.elementFromPoint(at.x, at.y)) ? at : null
}

const isFocused = () =>
  document.activeElement === document.querySelector('#dock-page [role="textbox"]')

const watchTap = () => {
  const field = document.querySelector('#dock-page [role="textbox"]')
  window.isAnswered = false
  const tap = { blurs: 0, focusedInTap: null }
  window.tap = tap
  field.addEventListener('blur', () => tap.blurs++)
  const note = () => (tap.focusedInTap = document.activeElement === field)
  window.addEventListener('click', note, { once: true })
  return true
}

const answer = () => {
  if (!window.answerNow) return false
  window.answerNow()
  return true
}

const read = (text) => {
  const field = document.querySelector('#dock-page [role="textbox"]')
  const said = field.innerText.replaceAll('\uFEFF', '').trim()
  if (text ? said.replaceAll(/\s+/g, ' ') !== text : !window.isAnswered) return null
  const caret = getSelection()
  const rest = document.createRange()
  rest.selectNodeContents(field)
  if (caret.rangeCount && field.contains(caret.focusNode))
    rest.setStart(caret.focusNode, caret.focusOffset)
  return {
    ...window.tap,
    focused: document.activeElement === field,
    caretAtEnd: rest.toString().replaceAll('\uFEFF', '') === '',
  }
}

async function open(d, name, { isUp, typed }) {
  await d.eval(show, name)
  const field = await d.until(`${name} to be drawn`, placeOf)
  assertEqual(await d.eval(isFocused), false, `${name}: an opened thread has no focus`)
  if (isUp || typed) {
    await d.press(field)
    await d.until(`${name}: the field to have the focus`, isFocused)
  }
  if (typed) await d.type(typed)
  if (!isUp) await d.eval(() => document.activeElement.blur())
}

async function tap(d, name, label) {
  const button = await d.until(`${label} in ${name}`, placeOf, label)
  await d.eval(watchTap)
  await d.press(button)
  if (name !== 'chat failed') await d.until(`${label} to ask the daemon`, answer)
}

async function checkEdit(d, name, { isUp, typed }) {
  const { edit } = KINDS[name]
  await open(d, name, { isUp, typed })
  await tap(d, name, edit)
  const text = typed && name !== 'chat failed' ? `${typed} ${MESSAGE}` : MESSAGE
  const seen = await d.until(`${name}: ${text} in the field`, read, text)
  const wanted = { blurs: 0, focusedInTap: true, focused: true, caretAtEnd: true }
  const label = `${name}, Edit, keyboard ${isUp ? 'up' : 'down'}, typed ${typed ?? 'nothing'}`
  assertEqual(JSON.stringify(seen), JSON.stringify(wanted), label)
}

async function checkRemove(d, name, isUp) {
  const { remove } = KINDS[name]
  if (!remove) return
  await open(d, name, { isUp })
  await tap(d, name, remove)
  const { blurs, focused } = await d.until(`${name}: the answer`, read)
  const wanted = { blurs: 0, focused: isUp }
  const label = `${name}, Remove, keyboard ${isUp ? 'up' : 'down'}`
  assertEqual(JSON.stringify({ blurs, focused }), JSON.stringify(wanted), label)
}

export async function checkEdits(d) {
  await d.eval(bePhone)
  await openDockPage(d)
  await d.eval(standAlone, MESSAGE)
  const wrong = []
  const note = (check) => check.catch((error) => wrong.push(error.message))
  for (const name of Object.keys(KINDS)) {
    for (const isUp of [true, false]) {
      await note(checkEdit(d, name, { isUp }))
      await note(checkEdit(d, name, { isUp, typed: TYPED }))
      await note(checkRemove(d, name, isUp))
    }
  }
  assertEqual(wrong.join('\n'), '', 'Edit raises the keyboard and Remove leaves it')
}

export default { name: 'edit-raises-keyboard', run: ({ d }) => checkEdits(d) }
