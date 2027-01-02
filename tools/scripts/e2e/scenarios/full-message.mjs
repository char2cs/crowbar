import { hook, resumeThread } from '../lib/fixture.mjs'
import { newThread, showSpace, untilActive } from '../lib/ui.mjs'
import { assert } from '../lib/wait.mjs'

const PHONE_WIDTH_PX = 393
const ABOVE_END_PX = 200
const SLACK_PX = 1
const WORDS = 'with some words that fill the line to its end and go on in the next one'

const paragraphs = Array.from({ length: 2000 }, (_, at) => `Mark${at}. ${WORDS}.`).join('\n\n')

const CASES = [
  { name: 'several rows', text: paragraphs },
  { name: 'one row', text: `${paragraphs}\n\n[1]: https://example.com\n` },
].flatMap((message) =>
  [false, true].flatMap((phone) => [0, ABOVE_END_PX].map((up) => ({ ...message, phone, up }))),
)

const shape = ({ phone, width }) => {
  const lists = [...document.querySelectorAll('[data-testid="agent-message-list"]')]
  const pane = lists.find((list) => list.clientHeight > 0)?.parentElement
  if (!pane) return false
  delete navigator.userAgent
  if (!phone) return true
  const agent = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'
  Object.defineProperty(navigator, 'userAgent', {
    configurable: true,
    get: () => agent,
  })
  pane.style.width = `${width}px`
  return true
}

const view = ({ up, tap, mark }) => {
  const lists = [...document.querySelectorAll('[data-testid="agent-message-list"]')]
  const list = lists.find((one) => one.clientHeight > 0)
  if (!list) return null
  const button = [...list.querySelectorAll('button')].find((b) =>
    b.textContent.includes('Show full'),
  )
  if (up) list.scrollTop -= up
  const placeOf = (word) => {
    const walker = document.createTreeWalker(list, NodeFilter.SHOW_TEXT)
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      const at = node.data.indexOf(`${word}. `)
      if (at < 0) continue
      const range = document.createRange()
      range.setStart(node, at)
      range.setEnd(node, at + word.length)
      return range.getBoundingClientRect().top
    }
    return null
  }
  const last = mark ?? list.textContent.match(/Mark\d+(?=\. )/g)?.at(-1)
  const seen = { mark: last, top: last && placeOf(last), button: !!button }
  const room = list.scrollHeight - list.scrollTop - list.clientHeight
  if (tap) button.click()
  return { ...seen, room, height: list.scrollHeight }
}

const settled = (d, what, arg, ready) => {
  let before = ''
  return d.until(what, view, arg).then(function again(now) {
    const text = JSON.stringify(now)
    if (ready(now) && text === before) return now
    before = text
    return new Promise((resolve) => setTimeout(resolve, 200))
      .then(() => d.eval(view, arg))
      .then(again)
  })
}

const labelOf = ({ name, phone, up }) =>
  `${name}, ${phone ? 'phone' : 'computer'}, ${up}px above the end`

async function tell({ d, daemon, home, space }, one) {
  const spaceId = await space(labelOf(one).replaceAll(/\W+/g, '-'))
  const thread = await resumeThread(daemon, await newThread(d, spaceId))
  const send = (event, payload) =>
    hook(daemon, home, thread, event, {
      session_id: `s-${thread.id}`,
      ...payload,
    })
  const say = (id, delta) =>
    send('message_delta', {
      turn_id: 't-full',
      message_id: id,
      index: 0,
      final: true,
      delta,
    })
  await send('session_start', {})
  await send('user_prompt', { prompt: labelOf(one) })
  await say('m-full', one.text)
  return { ...one, thread, say }
}

async function check(d, { thread, say, phone, up, ...one }) {
  await showSpace(d, thread.spaceId)
  await untilActive(d, thread.id)
  await d.until('the chat', shape, { phone, width: PHONE_WIDTH_PX })
  await settled(d, 'the preview', {}, ({ button, room }) => button && room < 2)
  if (up) await d.eval(view, { up })
  const before = await settled(d, 'the place', {}, () => true)
  await d.eval(view, { tap: true })
  const { mark } = before
  const stays = ({ top }, when) =>
    assert(
      top !== null && Math.abs(top - before.top) <= SLACK_PX,
      `${labelOf({ ...one, phone, up })}: ${mark} stood at ${before.top} and stands at ${top} ${when}`,
    )
  const after = await settled(d, 'the full message', { mark }, ({ button }) => !button)
  stays(after, 'after the tap')
  await say('m-more', `More. ${WORDS}.`)
  const more = await settled(d, 'more words', { mark }, ({ height }) => height > after.height)
  stays(more, 'while the answer goes on')
}

export default {
  name: 'full-message',
  async run(context) {
    const told = []
    for (const one of CASES) told.push(await tell(context, one))
    for (const one of told) await check(context.d, one)
  },
}
