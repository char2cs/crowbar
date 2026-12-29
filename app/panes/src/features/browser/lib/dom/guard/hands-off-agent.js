export function handsOffAgent() {
  const { window, Element, HTMLElement, HTMLInputElement, HTMLSelectElement, HTMLVideoElement } =
    globalThis
  const KEY = Symbol.for('crowbar.handsOff')
  const CHOOSERS = new Set(['file', 'color', 'date', 'datetime-local', 'month', 'time', 'week'])
  const PRESSES = ['pointerdown', 'mousedown', 'keydown']
  const FULL_SCREEN = ['requestFullscreen', 'webkitRequestFullscreen', 'webkitRequestFullScreen']
  const CHOOSER = 'its chooser stayed shut, only the user can choose there'
  const LIST = 'its list stayed shut, use browser_type to choose'
  const SCREEN = 'only the user can give a page the screen, the pointer or the printer'

  if (window[KEY]) return Object.assign(window[KEY], { on: true, kept: '' })
  const guard = (window[KEY] = { on: true, kept: '' })

  const lift = (event) => {
    if (event.isTrusted) guard.on = false
  }
  for (const press of PRESSES) window.addEventListener(press, lift, true)

  const chooses = (el) => el instanceof HTMLInputElement && CHOOSERS.has(el.type)
  const isList = (el) => el instanceof HTMLSelectElement
  const suggests = (el) => el instanceof HTMLInputElement && el.list
  const shut = (event, opens, why) => {
    if (!guard.on || !event.composedPath().some(opens)) return
    event.preventDefault()
    guard.kept = why
  }
  window.addEventListener('mousedown', (e) => shut(e, isList, LIST), true)
  window.addEventListener('click', (e) => shut(e, chooses, CHOOSER), true)
  window.addEventListener('click', (e) => shut(e, suggests, LIST), true)

  function refuse(owner, name, { why, answer = () => undefined, when = () => true }) {
    const real = owner?.[name]
    if (!real) return
    owner[name] = function (...args) {
      if (!guard.on || !when(this)) return real.apply(this, args)
      guard.kept = why
      return answer()
    }
  }
  const denied = () => Promise.reject(new TypeError(SCREEN))
  refuse(HTMLElement.prototype, 'click', {
    why: CHOOSER,
    when: (el) => !el.isConnected && chooses(el),
  })
  refuse(HTMLInputElement.prototype, 'showPicker', { why: CHOOSER })
  refuse(HTMLSelectElement.prototype, 'showPicker', { why: LIST })
  refuse(window, 'print', { why: SCREEN })
  refuse(HTMLVideoElement?.prototype, 'webkitEnterFullscreen', { why: SCREEN })
  refuse(Element.prototype, 'requestPointerLock', { why: SCREEN, answer: denied })
  for (const name of FULL_SCREEN) {
    refuse(Element.prototype, name, { why: SCREEN, answer: denied })
  }
  return guard
}
