import { hook, resumeThread } from '../lib/fixture.mjs'
import { newThread } from '../lib/ui.mjs'
import { assert, assertEqual } from '../lib/wait.mjs'

const heading = () => {
  const el = document.querySelector(
    '[data-view-root]:not([data-parked-view]) [data-testid="agent-working-heading"]',
  )
  if (!el) return null
  const style = getComputedStyle(el)
  const token = getComputedStyle(document.documentElement).getPropertyValue('--font-heading').trim()
  return {
    text: el.textContent,
    family: style.fontFamily,
    weight: style.fontWeight,
    token,
  }
}

export default {
  name: 'working-line',
  async run({ d, daemon, home, space }) {
    const thread = await resumeThread(daemon, await newThread(d, await space('working')))
    const send = (event, payload) =>
      hook(daemon, home, thread, event, { session_id: 's-work', ...payload })
    await send('session_start', {})
    await send('user_prompt', { prompt: 'think' })

    const verb = await d.until('the working heading', heading)
    assert(verb.text.endsWith('…'), `without reasoning the heading is a verb (got "${verb.text}")`)

    await send('reasoning_delta', {
      turn_id: 't-work',
      message_id: 'r1',
      index: 0,
      final: false,
      delta: '**Weighing the options**\nthe long body of the thought',
    })
    const thought = await d.until('the reasoning headline', () => {
      const h = document.querySelector(
        '[data-view-root]:not([data-parked-view]) [data-testid="agent-working-heading"]',
      )
      return h && h.textContent === 'Weighing the options' ? h.textContent : null
    })
    assertEqual(thought, 'Weighing the options', 'the heading shows the agent reasoning headline')
    assert(
      await d.eval(() =>
        document
          .querySelector('[data-view-root]:not([data-parked-view]) [data-testid="agent-reasoning"]')
          ?.textContent.includes('long body'),
      ),
      'the body sits under the heading',
    )

    const style = await d.eval(heading)
    const face = style.token.split(',')[0].replace(/["']/g, '').trim()
    assert(
      style.family.includes(face),
      `heading font-family ${style.family} should lead with the --font-heading token ${style.token}`,
    )
    assertEqual(style.weight, '400', 'the heading is not faux-bolded')
  },
}
