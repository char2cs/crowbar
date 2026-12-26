import { askHook, hook, resumeThread } from '../lib/fixture.mjs'
import { newThread, showSpace } from '../lib/ui.mjs'

const cardShown = (ws) => {
  const slot = document.querySelector(`[data-workspace-slot="${ws}"]`)
  return (
    !!slot &&
    slot.dataset.active === 'true' &&
    !!document.querySelector(
      '[data-view-root]:not([data-parked-view]) [data-testid="agent-choice-prompt"]',
    )
  )
}
const hiddenCard = (ws) => {
  const slot = document.querySelector(`[data-workspace-slot="${ws}"]`)
  return !!slot && slot.dataset.active !== 'true'
}

export default {
  name: 'permission-frame',
  async run({ d, daemon, home, space }) {
    const hidden = await resumeThread(daemon, await newThread(d, await space('permission-hidden')))
    await newThread(d, await space('permission-front'))
    await d.until('the first thread to be hidden behind the second', hiddenCard, hidden.id)

    await hook(daemon, home, hidden, 'session_start', { session_id: 's-perm' })
    await hook(daemon, home, hidden, 'user_prompt', {
      session_id: 's-perm',
      prompt: 'touch a file',
    })
    askHook(daemon, home, hidden, 'permission', {
      session_id: 's-perm',
      prompt_id: 'p1',
      tool_name: 'Bash',
      tool_input: { command: 'touch e2e-file' },
    })
    await showSpace(d, hidden.spaceId)
    await d
      .until('the permission card on the first shown frame', cardShown, hidden.id, {
        timeout: 8000,
      })
      .catch(async (err) => {
        const seen = await d.eval(
          (ws) => ({
            active: document.querySelector('[data-workspace-slot][data-active="true"]')?.dataset
              .workspaceSlot,
            want: ws,
            cards: document.querySelectorAll('[data-testid="agent-choice-prompt"]').length,
            composer: document.body.textContent.slice(-300),
          }),
          hidden.id,
        )
        throw new Error(`${err.message}: ${JSON.stringify(seen)}`)
      })
  },
}
