import { hook, resumeThread } from '../lib/fixture.mjs'
import { newThread, untilShown } from '../lib/ui.mjs'
import { assert } from '../lib/wait.mjs'

const order = () => {
  const view = document.querySelector('[data-view-root]:not([data-parked-view])')
  const list = view.querySelector('[data-testid="agent-message-list"]')
  const message = [...list.querySelectorAll('[data-index]')].find((row) =>
    row.textContent.includes('BEFORE-TOOL'),
  )
  const tool = [...view.querySelectorAll('[data-testid="agent-activity-tool"]')].find((row) =>
    row.textContent.includes('ORDER-CHECK'),
  )
  const rowOf = (element) => Number(element.closest('[data-index]')?.dataset.index ?? Number.MAX_SAFE_INTEGER)
  return {
    message: message ? rowOf(message) : -1,
    tool: tool ? rowOf(tool) : -1,
  }
}

export default {
  name: 'codex-order',
  async run({ d, daemon, home, space }) {
    const thread = await resumeThread(daemon, await newThread(d, await space('codex-order')))
    const base = {
      session_id: 's-order',
      turn_id: 't-order',
      message_id: 'm-order',
      final: false,
    }
    await hook(daemon, home, thread, 'session_start', { session_id: 's-order' })
    await hook(daemon, home, thread, 'user_prompt', {
      session_id: 's-order',
      prompt: 'speak, work, speak',
    })
    await hook(daemon, home, thread, 'message_delta', {
      ...base,
      index: 0,
      delta: 'BEFORE-TOOL ',
    })
    await d.until('the streamed text', () =>
      document
        .querySelector('[data-view-root]:not([data-parked-view])')
        ?.textContent.includes('BEFORE-TOOL'),
    )
    await hook(daemon, home, thread, 'tool_pre', {
      session_id: 's-order',
      tool_use_id: 'tool-order',
      tool_name: 'Bash',
      tool_input: { command: 'ORDER-CHECK' },
    })
    await untilShown(d, 'the tool row', 'ORDER-CHECK')
    await hook(daemon, home, thread, 'message_delta', {
      ...base,
      index: 1,
      delta: 'AFTER-TOOL',
    })
    await d.until('the grown text', () =>
      document
        .querySelector('[data-view-root]:not([data-parked-view])')
        ?.textContent.includes('AFTER-TOOL'),
    )

    await untilShown(d, 'the tool call after the text grew', 'ORDER-CHECK')

    const running = await d.eval(order)
    assert(running.message >= 0 && running.tool >= 0, `both rows rendered (${JSON.stringify(running)})`)
    assert(running.message < running.tool, `the bubble must stay above the tool row (${JSON.stringify(running)})`)

    await hook(daemon, home, thread, 'tool_post', {
      session_id: 's-order',
      tool_use_id: 'tool-order',
      tool_name: 'Bash',
    })
    await hook(daemon, home, thread, 'turn_stop', {
      session_id: 's-order',
      last_assistant_message: 'BEFORE-TOOL AFTER-TOOL',
    })
    await untilShown(d, 'the tool call of the finished turn', 'ORDER-CHECK')
    await d.until('the tool row to be filed in the finished turn', () =>
      [
        ...document.querySelectorAll(
          '[data-view-root]:not([data-parked-view]) [data-index] [data-testid="agent-activity-tool"]',
        ),
      ].some((row) => row.textContent.includes('ORDER-CHECK')),
    )
    const finished = await d.eval(order)
    assert(
      finished.message >= 0 && finished.tool >= 0,
      `both rows rendered when finished (${JSON.stringify(finished)})`,
    )
    assert(
      finished.message < finished.tool,
      `the finished bubble must stay above the tool row (${JSON.stringify(finished)})`,
    )
  },
}
