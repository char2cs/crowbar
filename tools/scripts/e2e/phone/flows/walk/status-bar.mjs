import { ANSWER, SPACES, THREADS } from '../../computer/household.mjs'
import { fits } from '../../driver/fits.mjs'
import { id, row, words } from '../../driver/target.mjs'
import { assert, until } from '../../../lib/wait.mjs'
import { chosenSpace, start } from '../../moves/connect.mjs'
import { tapTheStatusBar } from '../../moves/status-bar.mjs'
import { openThread } from '../../moves/walk.mjs'

const [STUDIO, GARDEN] = SPACES
const COUNT = 45
const LINES = 120
const NEXT_QUESTION = 'What is every boat called?'
const LAST = 'Every boat has its name.'
const PULLS = 2

export default {
  name: 'status-bar',
  async run(scene) {
    const { phone, household } = scene
    await household.crowd(COUNT)
    await start(scene, GARDEN)
    await phone.see({ idStart: 'row ' })
    const { parts } = await phone.list()
    const first = parts.find((part) => part.id.startsWith('row ')).label
    for (let pull = 0; pull < PULLS; pull += 1) await phone.pull('up')
    await leadsBackTo(phone, row(first))
    await phone.tap(id(`space ${household.spaces[STUDIO]}`))
    await phone.see(chosenSpace(household.spaces[STUDIO]))
    await openThread(phone, THREADS.finished)
    await phone.see(words(ANSWER))
    await writeALot(scene)
    await leadsBackTo(phone, words(ANSWER))
  },
}

async function writeALot({ phone, agent, household }) {
  const { finished } = household.threads
  const boats = Array.from({ length: LINES }, (_, at) => `Boat ${at + 1} is moored.`)
  await agent.hear(finished, NEXT_QUESTION)
  await agent.finish(finished, [...boats, LAST].join('\n\n'))
  await phone.reads(LAST)
}

async function leadsBackTo(phone, target) {
  phone.step('tap the status bar')
  assert(!(await isSeen(phone, target)), 'what stands at the top was scrolled away')
  await tapTheStatusBar(phone)
  await until('the page in front to come to its top', () => isSeen(phone, target))
}

async function isSeen(phone, target) {
  const { area, parts } = await phone.list()
  const isInside = (part) => part.area.y >= area.y && part.area.y < area.y + area.height
  return parts.some((part) => fits(target, part) && isInside(part))
}
