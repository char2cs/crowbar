import { hook, resumeThread } from '../lib/fixture.mjs'
import { newThread } from '../lib/ui.mjs'
import { assertEqual } from '../lib/wait.mjs'

const NARROW_PX = 420
const TABLE = '| Part | State | By | Since |\n|---|---|---|---|\n| Login | done | A | Mon |\n'

const layout = (width) => {
  const pane = document.querySelector('[data-view-root]:not([data-parked-view]) .agent-chat-pane')
  const table = pane?.querySelector('.agent-prose table')
  if (!table) return null
  pane.style.width = `${width}px`
  return {
    width: pane.offsetWidth,
    display: getComputedStyle(table).display,
    fills: table.offsetWidth === table.parentElement.clientWidth,
  }
}

export default {
  name: 'narrow-table',
  async run({ d, daemon, home, space }) {
    const thread = await resumeThread(daemon, await newThread(d, await space('narrow-table')))
    const send = (event, payload) =>
      hook(daemon, home, thread, event, { session_id: 's-table', ...payload })
    await send('session_start', {})
    await send('user_prompt', { prompt: 'who does what' })
    await send('message_delta', {
      turn_id: 't-table',
      message_id: 'm-table',
      index: 0,
      final: true,
      delta: TABLE,
    })
    const shown = await d.until('the table in a narrow chat', layout, NARROW_PX)
    assertEqual(shown.width, NARROW_PX, 'the chat is narrow')
    assertEqual(shown.display, 'table', 'a computer lays the table out as one')
    assertEqual(shown.fills, true, 'the table fills the text column')
  },
}
