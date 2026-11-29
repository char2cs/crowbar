/* global document, getComputedStyle -- runs in the page, not the app */
// eslint-disable-next-line @typescript-eslint/no-unused-vars -- the host evaluates this file as text, so nothing here references the name
function scrollProbe(x, y) {
  const SLACK = 1
  const EITHER_WAY = { back: true, ahead: true }

  const deepest = () => {
    let node = document.elementFromPoint(x, y)
    while (node?.shadowRoot) {
      const inner = node.shadowRoot.elementFromPoint(x, y)
      if (inner?.getRootNode() !== node.shadowRoot) break
      node = inner
    }
    return node
  }
  const above = (node) => node.assignedSlot ?? node.parentElement ?? node.getRootNode().host

  const overflowOf = (node, side) => {
    const own = getComputedStyle(node)[side]
    if (node !== document.scrollingElement) return own
    const passed = own === 'visible' || !own ? getComputedStyle(document.body)[side] : own
    return passed === 'visible' || !passed ? 'auto' : passed
  }

  const reach = (node, side, room, offset) => {
    if (room <= SLACK || !/auto|scroll/.test(overflowOf(node, side))) return null
    return { back: offset >= SLACK, ahead: room - offset >= SLACK }
  }
  const join = (a, b) => {
    if (!a || !b) return a ?? b
    return { back: a.back || b.back, ahead: a.ahead || b.ahead }
  }

  const first = deepest()
  if (!first) return null
  let handle = false
  let across = null
  let down = null
  for (let node = first; node; node = above(node)) {
    handle ||= node.matches('[data-swipe="handle"]')
    const keeps = node.matches('iframe, [data-swipe="keep"]') ? EITHER_WAY : null
    const wide = node.scrollWidth - node.clientWidth
    const tall = node.scrollHeight - node.clientHeight
    across = join(across, keeps ?? reach(node, 'overflowX', wide, node.scrollLeft))
    down = join(down, keeps ?? reach(node, 'overflowY', tall, node.scrollTop))
  }
  return { handle, x: across, y: down }
}
