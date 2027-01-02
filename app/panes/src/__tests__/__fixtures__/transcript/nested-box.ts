export function nestedBox(el: HTMLElement, top: number, overflowY = 'auto') {
  el.style.overflowY = overflowY
  Object.defineProperty(el, 'scrollHeight', { configurable: true, get: () => 500 })
  Object.defineProperty(el, 'clientHeight', { configurable: true, get: () => 100 })
  Object.defineProperty(el, 'scrollTop', { configurable: true, get: () => top })
  return el
}
