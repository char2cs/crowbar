import { THREADS } from '../../computer/household.mjs'
import { KEYBOARD } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { EMPTY_PAPER, THREAD_BACK, openThread, writeDraft } from '../../moves/walk.mjs'

const ON_THE_GLASS = 'half on the glass, '
const ON_THE_KEYS = 'half on keys'

export default {
  name: 'keyboard',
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
    await stayAway(phone)
    assertEqual(await agent.messages(household.threads.resting), [], 'nothing was sent')
  },
}

async function stayAway(phone) {
  phone.step('put the keyboard away and look at other threads')
  await phone.pull('down')
  await phone.seeGone(KEYBOARD)
  for (const title of [THREADS.finished, THREADS.resting]) {
    await phone.tap(THREAD_BACK)
    await phone.seeGone(THREAD_BACK)
    await openThread(phone, title)
    assertEqual(await phone.has(KEYBOARD), false, `the keyboard is up in ${title}`)
  }
  phone.step('leave the app and come back')
  await phone.leave()
  await phone.comeBack()
  assertEqual(await phone.has(KEYBOARD), false, 'the keyboard is up after the app was away')
  phone.step('and tap the box again')
  await phone.tap(EMPTY_PAPER)
  await phone.see(KEYBOARD)
}
