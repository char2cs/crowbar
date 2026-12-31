import { THREADS } from '../../computer/household.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { EMPTY_PAPER, openThread, writeDraft } from '../../moves/walk.mjs'

const ON_THE_GLASS = 'half on the glass, '
const ON_THE_KEYS = 'half on keys'

export default {
  name: 'keyboard',
  family: 'iPad',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await openThread(phone, THREADS.resting)
    await writeDraft(phone, ON_THE_GLASS)
    phone.step('go on with the keys of a keyboard that is plugged in')
    for (const letter of `${ON_THE_KEYS}x`) await phone.press(letter)
    await phone.press('delete')
    await phone.see({ ...EMPTY_PAPER, value: `${ON_THE_GLASS}${ON_THE_KEYS}` })
    phone.step('and on the glass again')
    await phone.type('.')
    await phone.see({ ...EMPTY_PAPER, value: `${ON_THE_GLASS}${ON_THE_KEYS}.` })
    assertEqual(await agent.messages(household.threads.resting), [], 'nothing was sent')
  },
}
