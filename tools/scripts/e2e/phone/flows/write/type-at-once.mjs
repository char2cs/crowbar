import { THREADS } from '../../computer/household.mjs'
import { found, row } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { FIELD, searchFor } from '../../moves/search.mjs'
import { EMPTY_PAPER, THREAD_BACK } from '../../moves/walk.mjs'

const SOUGHT = 'fence'
const TEXT = 'Every letter has its place, from the first to the last'

export default {
  name: 'type-at-once',
  family: 'iPhone',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await searchFor(phone, SOUGHT)
    await phone.see(found(THREADS.resting))
    phone.step('open the result and type there at once')
    await phone.tap(found(THREADS.resting))
    await phone.see(EMPTY_PAPER)
    await phone.tap(EMPTY_PAPER)
    await phone.type(TEXT)
    await phone.see({ ...EMPTY_PAPER, value: TEXT })
    assertEqual(await agent.messages(household.threads.resting), [], 'nothing was sent')
    await phone.tap(THREAD_BACK)
    await phone.see(row(THREADS.resting))
    await phone.seeGone(FIELD)
  },
}
