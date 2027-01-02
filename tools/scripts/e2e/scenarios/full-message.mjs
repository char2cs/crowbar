import { hook, resumeThread } from '../lib/fixture.mjs'
import { newThread, showSpace, untilActive } from '../lib/ui.mjs'
import { assert, until } from '../lib/wait.mjs'

const PHONE_WIDTH_PX = 393
const ABOVE_END_PX = 200
const SLACK_PX = 1
const SLIDE_PX = 60
const STILL_LOOKS = 5
const WORDS = 'with some words that fill the line to its end and go on in the next one'

const FIRST_MARK = 1000

const many = (line) =>
  Array.from({ length: 2000 }, (_, at) => line(`N${FIRST_MARK + at}. ${WORDS}.`, at)).join('\n')
const paragraphs = many((words) => `${words}\n`)
const HEAD = '| What | More |\n| --- | --- |\n'

const MESSAGES = [
  { name: 'several rows', text: paragraphs },
  { name: 'one row', text: `${paragraphs}\n\n[1]: https://example.com\n` },
  { name: 'list', places: [0], text: many((words) => `- ${words}`) },
  { name: 'numbered list', places: [0], text: many((words) => `1. ${words}`) },
  { name: 'table', places: [0], text: HEAD + many((words) => `| ${words} | more |`) },
  {
    name: 'wide table',
    places: [0],
    text:
      '| No | Way | What | One | Two | Three |\n| --- | --- | --- | --- | --- | --- |\n' +
      many(
        (_words, at) => `| ${at} | ${'x'.repeat(at / 400)} | N${FIRST_MARK + at}. | a | b | c |`,
      ),
  },
  { name: 'quote', places: [0], text: many((words) => `> ${words}\n>`) },
]

const CASES = MESSAGES.flatMap(({ places = [0, ABOVE_END_PX], ...message }) =>
  [false, true].flatMap((phone) => places.map((up) => ({ ...message, phone, up }))),
)

const beDevice = ({ phone, width }) => {
  delete navigator.userAgent
  document.adoptedStyleSheets = []
  if (!phone) return
  const agent = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'
  Object.defineProperty(navigator, 'userAgent', { configurable: true, get: () => agent })
  const narrow = new CSSStyleSheet()
  narrow.replaceSync(`.agent-chat-pane { width: ${width}px !important }`)
  document.adoptedStyleSheets = [narrow]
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
      const at = node.data.indexOf(`${word}.`)
      if (at < 0) continue
      const range = document.createRange()
      range.setStart(node, at)
      range.setEnd(node, at + word.length)
      return range.getBoundingClientRect().top
    }
    return null
  }
  const last = mark ?? list.textContent.match(/N\d+(?=\.)/g)?.at(-1)
  const seen = { mark: last, top: last && placeOf(last), button: !!button }
  const room = list.scrollHeight - list.scrollTop - list.clientHeight
  if (tap) button.click()
  return { ...seen, room, height: list.scrollHeight }
}

const slideTable = ({ mark, by }) => {
  const tables = [...document.querySelectorAll('.agent-prose > table')]
  const table = tables.find((one) => one.clientHeight > 0 && one.textContent.includes(mark))
  if (table) table.scrollLeft = by
}

const unevenLines = ({ slack }) => {
  const lists = [...document.querySelectorAll('[data-testid="agent-message-list"]')]
  const list = lists.find((one) => one.clientHeight > 0)
  const walker = document.createTreeWalker(list, NodeFilter.SHOW_TEXT)
  const lines = []
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!/N\d+\./.test(node.data)) continue
    const range = document.createRange()
    range.selectNodeContents(node)
    const { top, left } = range.getBoundingClientRect()
    lines.push({ mark: node.data.slice(0, 8), top, left })
  }
  const steps = lines.slice(1).map((line, at) => ({ ...line, step: line.top - lines[at].top }))
  const usual = steps[0].step
  const uneven = steps.filter(
    ({ step, left }) => Math.abs(step - usual) > slack || Math.abs(left - steps[0].left) > slack,
  )
  return { usual, left: steps[0].left, count: lines.length, uneven }
}

function settled(d, what, arg, ready) {
  const seen = []
  return until(what, async () => {
    const now = await d.eval(view, arg)
    seen.push(JSON.stringify(now))
    const isStill = seen.length > STILL_LOOKS && new Set(seen.slice(-STILL_LOOKS)).size === 1
    return now && isStill && ready(now) ? now : null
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
  await d.eval(beDevice, { phone, width: PHONE_WIDTH_PX })
  await showSpace(d, thread.spaceId)
  await untilActive(d, thread.id)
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
  await d.eval(slideTable, { mark, by: SLIDE_PX })
  await settled(d, 'the tables', { mark }, () => true)
  const { uneven, ...lines } = await d.eval(unevenLines, { slack: SLACK_PX })
  assert(
    uneven.length === 0,
    `${labelOf({ ...one, phone, up })}: ${JSON.stringify(uneven)} among ${JSON.stringify(lines)}`,
  )
}

export default {
  name: 'full-message',
  async run(context) {
    const told = []
    for (const one of CASES) told.push(await tell(context, one))
    for (const one of told) await check(context.d, one)
  },
}
